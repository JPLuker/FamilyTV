package com.jpluker.montessori;

import android.net.http.SslCertificate;
import android.net.http.SslError;
import java.io.ByteArrayInputStream;
import java.nio.charset.StandardCharsets;
import java.security.cert.CertificateException;
import java.security.cert.CertificateFactory;
import java.security.cert.X509Certificate;
import java.util.Arrays;
import org.junit.Test;
import org.junit.runner.RunWith;
import org.robolectric.RobolectricTestRunner;
import org.robolectric.annotation.Config;
import static org.junit.Assert.*;

@RunWith(RobolectricTestRunner.class)
@Config(sdk = 34)
public class ServerTrustTest {
    // A certificate made by the Montessori computer app, and its fingerprint.
    private static final String CERT = ""
            + "-----BEGIN CERTIFICATE-----\n"
            + "MIIBgjCCASigAwIBAgIPB2LunIvdeQYAgpLHrZyjMAoGCCqGSM49BAMCMCQxIjAg\n"
            + "BgNVBAMTGUZhbWlseVRWIG9uIHRoaXMgY29tcHV0ZXIwHhcNMjYxMjE2MTYwNDIw\n"
            + "WhcNNDYxMjE2MTcwNDIwWjAkMSIwIAYDVQQDExlGYW1pbHlUViBvbiB0aGlzIGNv\n"
            + "bXB1dGVyMFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEXFVHblUp0rTduSbSI7H+\n"
            + "3FC5yIk/zjPOmN0ZW11EMGlXLMTlKg2aHSUpe7dOrp8MnwaAYm/Z6SZPoNDoqE1k\n"
            + "2KM9MDswDgYDVR0PAQH/BAQDAgeAMBMGA1UdJQQMMAoGCCsGAQUFBwMBMBQGA1Ud\n"
            + "EQQNMAuCCWxvY2FsaG9zdDAKBggqhkjOPQQDAgNIADBFAiEA8ZaK2ZXbaIE0cd/2\n"
            + "JTWpPo7vxramLNCHmHSawwIuLQgCIG4iPCIPEwg4b+Vc3ppJIUbvP98PoGYsGCHV\n"
            + "koA58WDU\n"
            + "-----END CERTIFICATE-----\n";
    private static final String FINGERPRINT = "fca4a759dae11fa46b206d9f113437931d143e491458ba70788ff4aee46a2dba";

    private static X509Certificate cert() throws Exception {
        return (X509Certificate) CertificateFactory.getInstance("X.509")
                .generateCertificate(new ByteArrayInputStream(CERT.getBytes(StandardCharsets.US_ASCII)));
    }

    @Test public void proofMatchesTheComputerApp() {
        // The same values as TestPairingProofMatchesTheTVApp in the Go server.
        String secret = ServerTrust.secretHash("ABCDEF");
        assertEquals("e9c0f8b575cbfcb42ab3b78ecc87efa3b011d9a5d10b09fa4e96f240bf6a82f5", secret);
        byte[] nonce = new byte[32];
        Arrays.fill(nonce, (byte) 7);
        assertEquals("3aa88e65631cd429076da237cd02131cc1ae45a9ca03e66649cddcbf12ad51cd",
                ServerTrust.hex(ServerTrust.proof(secret, nonce, "00ff", "tv")));
        assertEquals("c447bbbda5e30fc8e287ea39a200903e21a522d72f0c5006cd82b4058629ca15",
                ServerTrust.hex(ServerTrust.proof(secret, nonce, "00ff", "server")));
    }

    @Test public void acceptsOnlyThePairedCertificate() throws Exception {
        X509Certificate cert = cert();
        assertEquals(FINGERPRINT, ServerTrust.fingerprint(cert));
        ServerTrust.pinned(FINGERPRINT).checkServerTrusted(new X509Certificate[]{cert}, "ECDHE_ECDSA");
        try {
            ServerTrust.pinned(FINGERPRINT.replace('f', 'e')).checkServerTrusted(new X509Certificate[]{cert}, "ECDHE_ECDSA");
            fail("accepted a certificate this TV didn't pair with");
        } catch (CertificateException expected) { /* refused */ }
        try {
            ServerTrust.pinned(FINGERPRINT).checkServerTrusted(new X509Certificate[0], "ECDHE_ECDSA");
            fail("accepted no certificate");
        } catch (CertificateException expected) { /* refused */ }
    }

    @Test public void webViewAcceptsThePairedComputerOnly() throws Exception {
        SslError error = new SslError(SslError.SSL_UNTRUSTED, new SslCertificate(cert()), "https://192.168.1.20:8443/watch");
        assertEquals(FINGERPRINT, ServerTrust.fingerprint(error.getCertificate()));
        assertTrue(ViewerActivity.pinnedCertificate("https://192.168.1.20:8443", FINGERPRINT, error));
        assertFalse(ViewerActivity.pinnedCertificate("https://192.168.1.20:8443", "", error));
        assertFalse(ViewerActivity.pinnedCertificate("https://192.168.1.20:8443", FINGERPRINT.replace('f', 'e'), error));
        assertFalse(ViewerActivity.pinnedCertificate("https://192.168.1.21:8443", FINGERPRINT, error));
        SslError plain = new SslError(SslError.SSL_UNTRUSTED, new SslCertificate(cert()), "http://192.168.1.20:8443/watch");
        assertFalse(ViewerActivity.pinnedCertificate("https://192.168.1.20:8443", FINGERPRINT, plain));
    }

    @Test public void hexRoundTrips() {
        assertArrayEquals(new byte[]{0, 15, (byte) 255}, ServerTrust.unhex("000fff"));
        assertNull(ServerTrust.unhex("0g"));
        assertNull(ServerTrust.unhex("abc"));
    }
}
