package com.jpluker.montessori;

import android.net.http.SslCertificate;
import android.os.Build;
import android.os.Bundle;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.security.SecureRandom;
import java.security.cert.CertificateException;
import java.security.cert.X509Certificate;
import java.util.Locale;
import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;
import javax.net.ssl.HostnameVerifier;
import javax.net.ssl.HttpsURLConnection;
import javax.net.ssl.SSLContext;
import javax.net.ssl.SSLException;
import javax.net.ssl.SSLSocketFactory;
import javax.net.ssl.TrustManager;
import javax.net.ssl.X509TrustManager;
import org.json.JSONObject;

/**
 * The Montessori computer app has its own certificate, which no TV trusts out of
 * the box. Before trusting it, the TV and the computer prove to each other that
 * they know the same pairing code, bound to the certificate the TV sees. Then
 * the TV remembers that certificate's fingerprint and accepts only it. A server
 * with a certificate the TV already trusts needs none of this.
 */
final class ServerTrust {
    static final int ITERATIONS = 60000;
    static final String LABEL = "montessori-pair-v1|";

    /** Something went wrong that the person at the TV can act on. */
    static class Problem extends IOException {
        Problem(String message) { super(message); }
    }

    /** The server's certificate needs a pairing code before this device trusts it. */
    static final class NeedsCode extends Problem {
        NeedsCode() { super("Type a pairing code from the Montessori dashboard first, so this device can check it's your Montessori."); }
    }

    private ServerTrust() {}

    static String hex(byte[] bytes) {
        StringBuilder out = new StringBuilder(bytes.length * 2);
        for (byte b : bytes) out.append(String.format(Locale.ROOT, "%02x", b & 255));
        return out.toString();
    }

    static byte[] unhex(String value) {
        if (value == null || value.length() % 2 != 0) return null;
        byte[] out = new byte[value.length() / 2];
        for (int i = 0; i < out.length; i++) {
            int hi = Character.digit(value.charAt(2 * i), 16), lo = Character.digit(value.charAt(2 * i + 1), 16);
            if (hi < 0 || lo < 0) return null;
            out[i] = (byte) (hi << 4 | lo);
        }
        return out;
    }

    static String sha256Hex(byte[] value) {
        try { return hex(MessageDigest.getInstance("SHA-256").digest(value)); }
        catch (GeneralSecurityException e) { throw new IllegalStateException(e); }
    }

    /** The SHA-256 the server stores for a pairing code or a phone-pairing secret. */
    static String secretHash(String code) { return sha256Hex(code.getBytes(StandardCharsets.UTF_8)); }

    static String fingerprint(X509Certificate cert) throws CertificateException {
        return sha256Hex(cert.getEncoded());
    }

    /** The certificate a WebView is warning about, as a fingerprint, or null. */
    static String fingerprint(SslCertificate cert) {
        if (cert == null) return null;
        try {
            if (Build.VERSION.SDK_INT >= 29) {
                X509Certificate x509 = cert.getX509Certificate();
                return x509 == null ? null : fingerprint(x509);
            }
            Bundle state = SslCertificate.saveState(cert);
            byte[] der = state == null ? null : state.getByteArray("x509-certificate");
            return der == null ? null : sha256Hex(der);
        } catch (CertificateException | RuntimeException e) {
            return null;
        }
    }

    /** What each side sends; the same as PairingProof on the server. */
    static byte[] proof(String secretHash, byte[] nonce, String fingerprint, String role) {
        try {
            Mac mac = Mac.getInstance("HmacSHA256");
            mac.init(new SecretKeySpec(secretHash.getBytes(StandardCharsets.US_ASCII), "HmacSHA256"));
            // PBKDF2-HMAC-SHA256 with one 32-byte block.
            mac.update(nonce);
            byte[] u = mac.doFinal(new byte[]{0, 0, 0, 1});
            byte[] key = u.clone();
            for (int i = 1; i < ITERATIONS; i++) {
                u = mac.doFinal(u);
                for (int j = 0; j < key.length; j++) key[j] ^= u[j];
            }
            Mac result = Mac.getInstance("HmacSHA256");
            result.init(new SecretKeySpec(key, "HmacSHA256"));
            return result.doFinal((LABEL + role + "|" + fingerprint).getBytes(StandardCharsets.UTF_8));
        } catch (GeneralSecurityException e) {
            throw new IllegalStateException(e);
        }
    }

    /** Accepts only the certificate with this fingerprint. */
    static X509TrustManager pinned(String fingerprint) {
        return new X509TrustManager() {
            @Override public void checkClientTrusted(X509Certificate[] chain, String type) throws CertificateException {
                throw new CertificateException("Not a server");
            }
            @Override public void checkServerTrusted(X509Certificate[] chain, String type) throws CertificateException {
                if (chain == null || chain.length == 0 || !MessageDigest.isEqual(
                        fingerprint(chain[0]).getBytes(StandardCharsets.US_ASCII), fingerprint.getBytes(StandardCharsets.US_ASCII)))
                    throw new CertificateException("This isn't the Montessori this device was paired with");
            }
            @Override public X509Certificate[] getAcceptedIssuers() { return new X509Certificate[0]; }
        };
    }

    static SSLSocketFactory socketFactory(X509TrustManager trust) {
        try {
            SSLContext context = SSLContext.getInstance("TLS");
            context.init(null, new TrustManager[]{trust}, new SecureRandom());
            return context.getSocketFactory();
        } catch (GeneralSecurityException e) {
            throw new IllegalStateException(e);
        }
    }

    /** The certificate itself is the identity; the address is a home IP. */
    static final HostnameVerifier ANY_NAME_FOR_THE_PINNED_CERT = (host, session) -> true;

    /** Records the certificate it's shown and accepts it, for a first look only. */
    private static final class Recorder implements X509TrustManager {
        volatile String seen;
        @Override public void checkClientTrusted(X509Certificate[] chain, String type) throws CertificateException {
            throw new CertificateException("Not a server");
        }
        @Override public void checkServerTrusted(X509Certificate[] chain, String type) throws CertificateException {
            if (chain == null || chain.length == 0) throw new CertificateException("No certificate");
            seen = fingerprint(chain[0]);
        }
        @Override public X509Certificate[] getAcceptedIssuers() { return new X509Certificate[0]; }
    }

    private static HttpsURLConnection open(String url, X509TrustManager trust) throws IOException {
        HttpsURLConnection conn = (HttpsURLConnection) new URL(url).openConnection();
        if (trust != null) {
            conn.setSSLSocketFactory(socketFactory(trust));
            conn.setHostnameVerifier(ANY_NAME_FOR_THE_PINNED_CERT);
        }
        conn.setInstanceFollowRedirects(false);
        conn.setConnectTimeout(4000);
        conn.setReadTimeout(15000);
        conn.setUseCaches(false);
        return conn;
    }

    private static String read(HttpsURLConnection conn, boolean error) throws IOException {
        try (InputStream in = error ? conn.getErrorStream() : conn.getInputStream()) {
            if (in == null) return "";
            ByteArrayOutputStream body = new ByteArrayOutputStream();
            byte[] buffer = new byte[512];
            int count;
            while ((count = in.read(buffer)) != -1) {
                if (body.size() + count > 8192) throw new IOException("Too long");
                body.write(buffer, 0, count);
            }
            return body.toString("UTF-8");
        }
    }

    /**
     * Checks the server at origin can be trusted. Returns null when the TV
     * already trusts its certificate, or the fingerprint to remember once the
     * pairing code proved it. secretHash is {@link #secretHash} of the code.
     * Runs on a background thread: the proof takes a moment on purpose.
     * Without a code, an unknown certificate throws {@link NeedsCode}.
     */
    static String establish(String origin, String secretHash) throws IOException {
        if (!origin.startsWith("https://")) return null; // the local test address in debug builds
        HttpsURLConnection conn = open(origin + "/api/health", null);
        try {
            conn.getResponseCode();
            return null;
        } catch (SSLException e) {
            // Not a certificate this TV knows. Is it a Montessori computer?
        } finally {
            conn.disconnect();
        }
        Recorder recorder = new Recorder();
        conn = open(origin + "/api/health", recorder);
        String seen;
        try {
            if (conn.getResponseCode() != 200 || !"Montessori".equals(new JSONObject(read(conn, false)).optString("service")))
                throw new Problem("That address isn't a Montessori computer.");
            seen = recorder.seen;
        } catch (org.json.JSONException e) {
            throw new Problem("That address isn't a Montessori computer.");
        } finally {
            conn.disconnect();
        }
        if (seen == null) throw new Problem("Montessori couldn't check that computer. Try again.");
        if (secretHash == null) throw new NeedsCode();

        byte[] nonce = new byte[32];
        new SecureRandom().nextBytes(nonce);
        byte[] mine = proof(secretHash, nonce, seen, "tv");
        conn = open(origin + "/api/pairing/check", pinned(seen));
        try {
            conn.setRequestMethod("POST");
            conn.setDoOutput(true);
            conn.setRequestProperty("Content-Type", "application/json");
            byte[] body = new JSONObject().put("nonce", hex(nonce)).put("proof", hex(mine)).toString().getBytes(StandardCharsets.UTF_8);
            conn.setFixedLengthStreamingMode(body.length);
            try (OutputStream out = conn.getOutputStream()) { out.write(body); }
            int status = conn.getResponseCode();
            if (status == 403) throw new Problem("That code doesn't match this Montessori computer. Check the code, or get a new one on the dashboard.");
            if (status == 429) throw new Problem("Too many tries. Wait a minute, then try again.");
            if (status == 404) throw new Problem("This Montessori needs an HTTPS certificate your TV trusts. See the setup guide.");
            if (status != 200) throw new Problem("Montessori couldn't check that computer. Try again.");
            byte[] theirs = unhex(new JSONObject(read(conn, false)).optString("proof"));
            if (theirs == null || !MessageDigest.isEqual(theirs, proof(secretHash, nonce, seen, "server")))
                throw new Problem("That computer couldn't prove it's your Montessori, so this TV didn't connect.");
            return seen;
        } catch (org.json.JSONException e) {
            throw new Problem("Montessori couldn't check that computer. Try again.");
        } finally {
            conn.disconnect();
        }
    }
}
