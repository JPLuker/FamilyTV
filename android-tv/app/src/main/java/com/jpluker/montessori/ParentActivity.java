package com.jpluker.montessori;

import android.app.Activity;
import android.app.DownloadManager;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.net.Uri;
import android.net.http.SslError;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.webkit.CookieManager;
import android.webkit.SslErrorHandler;
import android.webkit.URLUtil;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Toast;

/**
 * Runs the parent dashboard inside the app, so parents never need a separate
 * browser. Closing this screen signs the parent out on this device, so a
 * child who picks up the device next cannot reach the dashboard.
 */
public final class ParentActivity extends Activity {
    static final String EXTRA_SERVER = "server";
    /** The fingerprint of a Montessori computer's own certificate, checked with a pairing code. */
    static final String EXTRA_PIN = "pin";
    private static final int PICK_FILE = 1;
    private WebView dashboard;
    private String server, pin;
    private boolean warned;
    private ValueCallback<Uri[]> pendingFile;

    @Override public void onCreate(Bundle saved) {
        super.onCreate(saved);
        ViewerWindow.configure(this);
        server = ViewerActivity.origin(String.valueOf(getIntent().getStringExtra(EXTRA_SERVER)),
                getString(R.string.local_test_origin));
        if (server == null) { finish(); return; }
        pin = getIntent().getStringExtra(EXTRA_PIN);
        if (pin == null) pin = "";
        dashboard = new WebView(this);
        dashboard.getSettings().setJavaScriptEnabled(true);
        dashboard.getSettings().setDomStorageEnabled(true);
        dashboard.getSettings().setAllowFileAccess(false);
        dashboard.getSettings().setAllowContentAccess(false);
        CookieManager.getInstance().setAcceptThirdPartyCookies(dashboard, false);
        dashboard.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest req) {
                if (sameServer(req.getUrl())) return false;
                openOutside(req.getUrl());
                return true;
            }
            @Override public void onReceivedSslError(WebView view, SslErrorHandler handler, SslError error) {
                if (ViewerActivity.pinnedCertificate(server, pin, error)) { handler.proceed(); return; }
                handler.cancel();
                if (warned) return;
                warned = true;
                new android.app.AlertDialog.Builder(ParentActivity.this)
                        .setMessage("This device hasn't checked this Montessori yet. Go back, type a pairing code from the dashboard, then choose Parent mode.")
                        .setPositiveButton("OK", (d, w) -> finish()).setCancelable(false).show();
            }
        });
        dashboard.setWebChromeClient(new WebChromeClient() {
            @Override public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback, FileChooserParams params) {
                if (pendingFile != null) pendingFile.onReceiveValue(null);
                pendingFile = callback;
                try {
                    startActivityForResult(params.createIntent(), PICK_FILE);
                    return true;
                } catch (ActivityNotFoundException e) {
                    pendingFile = null;
                    return false;
                }
            }
        });
        dashboard.setDownloadListener((url, agent, disposition, mime, length) -> download(url, disposition, mime));
        setContentView(dashboard);
        dashboard.requestFocus();
        dashboard.loadUrl(server + "/?parent-mode=1");
    }

    boolean sameServer(Uri url) {
        Uri configured = Uri.parse(server);
        return configured.getScheme().equalsIgnoreCase(String.valueOf(url.getScheme()))
                && configured.getEncodedAuthority().equalsIgnoreCase(String.valueOf(url.getEncodedAuthority()));
    }

    // Source links and guides open in the device's browser. Nothing else leaves the app.
    private void openOutside(Uri url) {
        String scheme = String.valueOf(url.getScheme()).toLowerCase(java.util.Locale.ROOT);
        if (!scheme.equals("https") && !scheme.equals("http")) return;
        try { startActivity(new Intent(Intent.ACTION_VIEW, url)); }
        catch (ActivityNotFoundException e) { Toast.makeText(this, "No browser is installed.", Toast.LENGTH_LONG).show(); }
    }

    // Exports (profiles, facts) are saved to Downloads with the parent's sign-in cookie.
    private void download(String url, String disposition, String mime) {
        Uri uri = Uri.parse(url);
        if (!sameServer(uri)) return;
        String name = URLUtil.guessFileName(url, disposition, mime);
        if (!pin.isEmpty()) {
            // Android's downloader can't check a Montessori computer's own certificate.
            Toast.makeText(this, "Save " + name + " from the dashboard on the Montessori computer instead.", Toast.LENGTH_LONG).show();
            return;
        }
        try {
            DownloadManager.Request request = new DownloadManager.Request(uri)
                    .addRequestHeader("Cookie", String.valueOf(CookieManager.getInstance().getCookie(url)))
                    .setMimeType(mime)
                    .setNotificationVisibility(DownloadManager.Request.VISIBILITY_VISIBLE_NOTIFY_COMPLETED);
            if (Build.VERSION.SDK_INT >= 29) request.setDestinationInExternalPublicDir(Environment.DIRECTORY_DOWNLOADS, name);
            else request.setDestinationInExternalFilesDir(this, Environment.DIRECTORY_DOWNLOADS, name);
            ((DownloadManager) getSystemService(DOWNLOAD_SERVICE)).enqueue(request);
            Toast.makeText(this, "Saving " + name + " to Downloads.", Toast.LENGTH_LONG).show();
        } catch (RuntimeException e) {
            Toast.makeText(this, "This device could not save " + name + ".", Toast.LENGTH_LONG).show();
        }
    }

    @Override protected void onActivityResult(int request, int result, Intent data) {
        super.onActivityResult(request, result, data);
        if (request != PICK_FILE || pendingFile == null) return;
        pendingFile.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(result, data));
        pendingFile = null;
    }

    @Override public void onBackPressed() {
        if (dashboard != null && dashboard.canGoBack()) dashboard.goBack();
        else super.onBackPressed();
    }

    @Override protected void onPause() {
        if (dashboard != null) dashboard.onPause();
        if (isFinishing()) signOut();
        super.onPause();
    }

    @Override protected void onResume() {
        super.onResume();
        if (dashboard != null) dashboard.onResume();
    }

    @Override protected void onDestroy() {
        signOut();
        if (dashboard != null) {
            dashboard.stopLoading();
            dashboard.destroy();
            dashboard = null;
        }
        super.onDestroy();
    }

    // Ask the server to end the session, then drop the cookie on this device
    // even if the request does not finish. Viewer pairing cookies are kept.
    private void signOut() {
        if (server == null) return;
        if (dashboard != null)
            dashboard.evaluateJavascript("fetch('/api/logout',{method:'POST',credentials:'same-origin'}).catch(()=>{})", null);
        CookieManager cookies = CookieManager.getInstance();
        cookies.setCookie(server, "montessori_admin=; Max-Age=0; Path=/");
        cookies.flush();
    }
}
