package com.jpluker.montessori;

import android.app.Activity;
import android.app.AlertDialog;
import android.graphics.Bitmap;
import android.widget.ImageView;
import com.google.zxing.WriterException;
import com.google.zxing.common.BitMatrix;
import java.security.NoSuchAlgorithmException;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.text.InputType;
import android.view.View;
import android.net.http.SslError;
import android.os.Handler;
import android.os.Looper;
import android.webkit.CookieManager;
import android.webkit.SslErrorHandler;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import java.io.ByteArrayInputStream;
import java.io.IOException;
import java.net.URI;
import java.util.Locale;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public final class ViewerActivity extends Activity {
    private WebView viewer;
    private String server;
    private ServerDiscovery discovery;
    private int pairingGeneration;
    private final ExecutorService trustWork = Executors.newSingleThreadExecutor();
    private final Handler main = new Handler(Looper.getMainLooper());

    @Override public void onCreate(Bundle saved) {
        super.onCreate(saved);
        ViewerWindow.configure(this);
        server = getPreferences(MODE_PRIVATE).getString("server", "");
        if (origin(server, getString(R.string.local_test_origin)) == null) showPairing();
        else if (getPreferences(MODE_PRIVATE).getBoolean("parentMode",false)) showParentHome();
        else openViewer("");
    }

    private void showPairing() {
        destroyViewer();
        ScrollView scroll = new ScrollView(this);
        LinearLayout form = new LinearLayout(this);
        form.setOrientation(LinearLayout.VERTICAL);
        boolean tv = getResources().getBoolean(R.bool.television);
        int margin = (int)((tv ? 32 : 20) * getResources().getDisplayMetrics().density);
        form.setPadding(margin, margin, margin, margin);
        scroll.addView(form);
        TextView heading = new TextView(this);
        heading.setText("Pair Montessori");
        heading.setTextSize(36);
        heading.setTypeface(getResources().getFont(R.font.jua));
        heading.setPadding(0, 0, 0, margin / 2);
        form.addView(heading);
        TextView intro = new TextView(this);
        intro.setText("First Montessori finds your home server. Then choose what this device is for.");
        intro.setTextSize(18);
        intro.setPadding(0, 0, 0, margin / 2);
        form.addView(intro);
        int generation = ++pairingGeneration;
        stopDiscovery();
        TextView found = new TextView(this);
        found.setText("Searching for Montessori servers…");
        form.addView(found);
        LinearLayout choices=new LinearLayout(this);
        choices.setOrientation(LinearLayout.VERTICAL);
        form.addView(choices);
        Button advanced=new Button(this);
        advanced.setText("Advanced server address");
        form.addView(advanced);
        LinearLayout manual=new LinearLayout(this);
        manual.setOrientation(LinearLayout.VERTICAL);
        manual.setVisibility(View.GONE);
        form.addView(manual);
        EditText address = field(manual, getString(R.string.local_test_origin).isEmpty() ? "Montessori HTTPS address" : "Montessori server address", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        address.setText(server);
        advanced.setOnClickListener(v -> {manual.setVisibility(View.VISIBLE);address.requestFocus();});
        discovery=new ServerDiscovery(this, candidate -> {
            if(generation!=pairingGeneration || isDestroyed())return;
            if(choices.getChildCount()==0 && address.getText().length()==0)address.setText(candidate);
            found.setText("Montessori server: "+address.getText());
            Button choice=new Button(this);
            choice.setText(candidate);choices.addView(choice);
            choice.setOnClickListener(v->{address.setText(candidate);found.setText("Montessori server: "+candidate);});
        });
        discovery.start(getString(R.string.local_test_origin));
        found.postDelayed(()->{if(generation==pairingGeneration && choices.getChildCount()==0)found.setText("No server found. Use Advanced server address.");},4500);
        form.addView(section("A child's screen", "On the parent dashboard, choose Get pairing code, then type the code here.", margin));
        EditText code = field(form, "Pairing code from the parent dashboard", InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_CHARACTERS);
        Button join = new Button(this);
        join.setText("Open viewer");
        addPairingButton(form, join, margin / 3);
        join.setOnClickListener(v -> {
            String origin = origin(address.getText().toString().trim(), getString(R.string.local_test_origin));
            if (origin == null) { manual.setVisibility(View.VISIBLE); address.setError("Enter an HTTPS address or the configured local test address."); address.requestFocus(); return; }
            String key = code.getText().toString().trim().replace("-", "").toUpperCase(Locale.ROOT);
            if (!key.matches("[A-Z2-7]{6}|[A-Z2-7]{13}")) { code.setError("Enter the six-character code shown on the parent dashboard."); code.requestFocus(); return; }
            checkThen(origin, ServerTrust.secretHash(key), join, code, () -> {
                getPreferences(MODE_PRIVATE).edit().putBoolean("parentMode",false).apply();
                openViewer(key);
            });
        });
        if (tv) addPhonePairing(form, address, margin);
        form.addView(section("A parent's device", "Manage profiles, videos and screens here. You sign in with your parent password.", margin));
        Button parent=new Button(this);
        parent.setText("Parent mode");
        addPairingButton(form, parent, margin / 3);
        parent.setOnClickListener(v->{
            String target=origin(address.getText().toString().trim(),getString(R.string.local_test_origin));
            if(target==null){manual.setVisibility(View.VISIBLE);address.setError("Choose or enter your Montessori server.");address.requestFocus();return;}
            // A Montessori computer is trusted once this device has checked a code with it.
            String typed=code.getText().toString().trim().replace("-", "").toUpperCase(Locale.ROOT);
            String hash=typed.matches("[A-Z2-7]{6}|[A-Z2-7]{13}")?ServerTrust.secretHash(typed):null;
            if(hash==null&&target.equals(server)&&!pin().isEmpty()){openParentMode();return;}
            checkThen(target,hash,parent,code,this::openParentMode);
        });
        setContentView(scroll);
        if (tv) code.requestFocus();
    }

    private void openParentMode() {
        getPreferences(MODE_PRIVATE).edit().putBoolean("parentMode",true).apply();
        showParentHome();
        launchParentDashboard();
    }
    private void launchParentDashboard() {
        startActivity(new Intent(this, ParentActivity.class).putExtra(ParentActivity.EXTRA_SERVER, server).putExtra(ParentActivity.EXTRA_PIN, pin()));
    }
    /** The fingerprint of the Montessori computer this device trusts, or "". */
    private String pin() { return getPreferences(MODE_PRIVATE).getString("pin", ""); }

    /**
     * Checks this device can trust the server at origin, then saves it and
     * continues. A Montessori computer proves it knows the code first; the
     * check takes a moment, so it runs off the main thread.
     */
    private void checkThen(String origin, String secretHash, Button button, EditText errors, Runnable then) {
        CharSequence label = button.getText();
        button.setEnabled(false);
        button.setText("Checking…");
        int generation = pairingGeneration;
        trustWork.execute(() -> {
            String fingerprint = null, problem = null;
            try { fingerprint = ServerTrust.establish(origin, secretHash); }
            catch (ServerTrust.Problem e) { problem = e.getMessage(); }
            catch (IOException e) { problem = "Montessori couldn't reach that address. Check the computer or server is on and on the same Wi-Fi."; }
            String found = fingerprint, message = problem;
            main.post(() -> {
                if (isDestroyed() || generation != pairingGeneration) return;
                button.setEnabled(true);
                button.setText(label);
                if (message != null) { errors.setError(message); errors.requestFocus(); return; }
                server = origin;
                android.content.SharedPreferences.Editor edit = getPreferences(MODE_PRIVATE).edit().putString("server", server);
                if (found == null) edit.remove("pin"); else edit.putString("pin", found);
                edit.apply();
                then.run();
            });
        });
    }
    private void showParentHome() {
        pairingGeneration++;
        stopDiscovery();
        LinearLayout form=new LinearLayout(this);
        form.setOrientation(LinearLayout.VERTICAL);
        TextView title=new TextView(this);
        title.setText("Montessori parent mode");
        title.setTypeface(getResources().getFont(R.font.jua));
        title.setTextSize(32);
        int margin=(int)(24 * getResources().getDisplayMetrics().density);
        form.setPadding(margin,margin,margin,margin);
        form.addView(title);
        Button manage=new Button(this);
        manage.setText("Open parent dashboard");
        form.addView(manage);
        manage.setOnClickListener(v->launchParentDashboard());
        Button setup=new Button(this);
        setup.setText("Device setup");
        form.addView(setup);
        setup.setOnClickListener(v->showPairing());
        setContentView(form);
        manage.requestFocus();
    }

    private void addPhonePairing(LinearLayout form, EditText address, int margin) {
        Button scan = new Button(this);
        scan.setText("Pair using a phone");
        addPairingButton(form, scan, margin / 3);
        scan.setOnClickListener(v -> {
            String origin = origin(address.getText().toString().trim(), getString(R.string.local_test_origin));
            if (origin == null) { address.setError("Check your Montessori server address."); address.requestFocus(); return; }
            String phone = discovery == null ? null : discovery.phoneAddress(origin);
            showPhonePairing(origin, phone == null ? origin : phone, scan, address);
        });
    }
    private LinearLayout section(String title, String help, int margin) {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        box.setPadding(0, margin, 0, margin / 4);
        TextView name = new TextView(this);
        name.setText(title);
        name.setTextSize(24);
        name.setTypeface(getResources().getFont(R.font.jua));
        box.addView(name);
        TextView text = new TextView(this);
        text.setText(help);
        text.setTextSize(16);
        box.addView(text);
        return box;
    }
    private void addPairingButton(LinearLayout form, Button button, int spacing) {
        LinearLayout.LayoutParams layout = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        layout.topMargin = spacing;
        form.addView(button, layout);
    }

    private void showPhonePairing(String origin, String phoneAddress, Button button, EditText errors) {
        try {
            PhonePairing pairing = new PhonePairing(phoneAddress);
            BitMatrix matrix = pairing.matrix;
            Bitmap bitmap = Bitmap.createBitmap(matrix.getWidth(), matrix.getHeight(), Bitmap.Config.ARGB_8888);
            int[] row = new int[matrix.getWidth()];
            for (int y = 0; y < matrix.getHeight(); y++) {
                for (int x = 0; x < row.length; x++) row[x] = matrix.get(x, y) ? 0xff000000 : 0xffffffff;
                bitmap.setPixels(row, 0, row.length, 0, y, row.length, 1);
            }
            ImageView image = new ImageView(this);
            image.setAdjustViewBounds(true);
            image.setImageBitmap(bitmap);
            image.setContentDescription("Scan with the parent's phone to choose a profile");
            new AlertDialog.Builder(this).setTitle("Pair TV " + pairing.identifier)
                    .setMessage("Scan with your phone. Confirm this TV code under Household devices, then open the viewer.")
                    .setView(image).setNegativeButton("Cancel", null)
                    .setPositiveButton("Open paired viewer", (dialog, which) ->
                        checkThen(origin, pairing.challenge, button, errors, () -> {
                            getPreferences(MODE_PRIVATE).edit().putBoolean("parentMode",false).apply();
                            openViewer(pairing.secret);
                        })).show();
        } catch (NoSuchAlgorithmException | WriterException | IllegalArgumentException ex) {
            new AlertDialog.Builder(this).setMessage("QR pairing is unavailable. Use the pairing code instead.")
                    .setPositiveButton("OK", null).show();
        }
    }
    private EditText field(LinearLayout form, String label, int type) {
        TextView text = new TextView(this);
        text.setText(label);
        form.addView(text);
        EditText input = new EditText(this);
        input.setSingleLine(true);
        input.setInputType(type);
        input.setId(View.generateViewId());
        text.setLabelFor(input.getId());
        form.addView(input);
        return input;
    }
    static String origin(String value, String localTestOrigin) {
        try {
            URI uri = URI.create(value);
            if (uri.getHost() == null || uri.getUserInfo() != null
                    || uri.getQuery() != null || uri.getFragment() != null || (!uri.getPath().isEmpty() && !uri.getPath().equals("/"))
                    || uri.getPort() == 0 || uri.getPort() > 65535) return null;
            if ("https".equalsIgnoreCase(uri.getScheme())) return "https://" + uri.getRawAuthority();
            String origin = uri.getScheme() + "://" + uri.getRawAuthority();
            return origin.equals(localTestOrigin) ? origin : null;
        } catch (IllegalArgumentException ex) { return null; }
    }
    private boolean allowed(Uri url, boolean top) {
        Uri configured = Uri.parse(server);
        if (!configured.getScheme().equals(url.getScheme()) || !configured.getEncodedAuthority().equalsIgnoreCase(url.getEncodedAuthority())) return false;
        String path = url.getEncodedPath();
        if ("/watch".equals(path)) return true;
        return !top && path != null && !path.contains("%") && !path.contains("..") &&
                (path.startsWith("/assets/") || path.equals("/api/watch") || path.startsWith("/api/watch/"));
    }
    static boolean pinnedCertificate(String server, String pin, SslError error) {
        if (pin == null || pin.isEmpty() || error == null || server == null) return false;
        Uri configured = Uri.parse(server), url = Uri.parse(String.valueOf(error.getUrl()));
        return "https".equals(url.getScheme()) && configured.getEncodedAuthority().equalsIgnoreCase(String.valueOf(url.getEncodedAuthority()))
                && pin.equals(ServerTrust.fingerprint(error.getCertificate()));
    }
    private void stopDiscovery() {
        if(discovery!=null){discovery.close();discovery=null;}
    }
    private void openViewer(String key) {
        pairingGeneration++;stopDiscovery();
        destroyViewer();
        viewer = new WebView(this);
        viewer.getSettings().setJavaScriptEnabled(true);
        viewer.getSettings().setUserAgentString(viewer.getSettings().getUserAgentString() +
                (getResources().getBoolean(R.bool.television) ? " Montessori-AndroidTV" : " Montessori-AndroidTV Montessori-Handheld"));
        viewer.getSettings().setAllowFileAccess(false);
        viewer.getSettings().setAllowContentAccess(false);
        CookieManager.getInstance().setAcceptThirdPartyCookies(viewer, false);
        viewer.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest req) {
                if (req.isForMainFrame() && req.getUrl().toString().equals(server + "/watch/native")) {
                    startActivityForResult(new Intent(ViewerActivity.this, PlaybackActivity.class).putExtra("server", server).putExtra("pin", pin()), 1);
                    return true;
                }
                return !allowed(req.getUrl(), req.isForMainFrame());
            }
            // A Montessori computer's own certificate: accepted only if it's the
            // one this TV checked with the pairing code.
            @Override public void onReceivedSslError(WebView view, SslErrorHandler handler, SslError error) {
                if (pinnedCertificate(server, pin(), error)) handler.proceed();
                else handler.cancel();
            }
            // The computer may have a new address after a restart or a new router.
            // Montessori looks for the same computer, by the certificate it trusts, before asking for a new code.
            @Override public void onReceivedError(WebView view, WebResourceRequest req, android.webkit.WebResourceError error) {
                if (req.isForMainFrame()) findMovedComputer();
            }
            @Override public WebResourceResponse shouldInterceptRequest(WebView view, WebResourceRequest req) {
                if (allowed(req.getUrl(), req.isForMainFrame())) return null;
                return new WebResourceResponse("text/plain","UTF-8",new ByteArrayInputStream(new byte[0]));
            }
        });
        setContentView(viewer);
        viewer.requestFocus();
        viewer.loadUrl(server + "/watch" + (key.isEmpty() ? "" : "#" + key));
    }
    private boolean searching;
    private void findMovedComputer() {
        if (searching || pin().isEmpty()) return;
        searching = true;
        destroyViewer();
        int generation = ++pairingGeneration;
        LinearLayout screen = new LinearLayout(this);
        screen.setOrientation(LinearLayout.VERTICAL);
        int margin = (int)(32 * getResources().getDisplayMetrics().density);
        screen.setPadding(margin, margin, margin, margin);
        TextView status = new TextView(this);
        status.setTextSize(24);
        status.setText("Looking for your Montessori computer…");
        screen.addView(status);
        Button retry = new Button(this);
        retry.setText("Try again");
        retry.setVisibility(View.GONE);
        retry.setOnClickListener(v -> {searching = false; openViewer("");});
        screen.addView(retry);
        Button pair = new Button(this);
        pair.setText("Pair again");
        pair.setOnClickListener(v -> {searching = false; showPairing();});
        screen.addView(pair);
        setContentView(screen);
        stopDiscovery();
        String trusted = pin();
        discovery = new ServerDiscovery(this, candidate -> {
            if (generation != pairingGeneration || isDestroyed() || discovery == null) return;
            if (!trusted.equals(discovery.fingerprint(candidate))) return;
            // Back at the same address, or found at a new one.
            if (candidate.equals(server)) {searching = false; openViewer("");}
            else moveTo(candidate);
        });
        discovery.start(getString(R.string.local_test_origin));
        status.postDelayed(() -> {
            if (generation != pairingGeneration || !searching) return;
            status.setText("Montessori couldn't reach your computer. Check that it's on and on the same Wi-Fi as this TV.");
            retry.setVisibility(View.VISIBLE);
            retry.requestFocus();
        }, 15000);
    }
    /** The same computer at a new address: keep this screen's place with it, and carry on. */
    private void moveTo(String candidate) {
        android.webkit.CookieManager cookies = android.webkit.CookieManager.getInstance();
        String saved = cookies.getCookie(server + "/api/watch");
        if (saved != null) for (String part : saved.split(";")) {
            String cookie = part.trim();
            if (cookie.startsWith("montessori_viewer="))
                cookies.setCookie(candidate + "/api/watch", cookie + "; Path=/api/watch; Max-Age=31536000; Secure; HttpOnly; SameSite=Strict");
        }
        cookies.flush();
        server = candidate;
        getPreferences(MODE_PRIVATE).edit().putString("server", server).apply();
        searching = false;
        openViewer("");
    }
    private void destroyViewer() {
        if (viewer == null) return;
        setContentView(new View(this));
        viewer.stopLoading();
        viewer.destroy();
        viewer = null;
    }
    @Override protected void onActivityResult(int request,int result,Intent data) {
        super.onActivityResult(request,result,data);
        if(request==1 && result==RESULT_OK && viewer!=null)
            viewer.evaluateJavascript("window.dispatchEvent(new Event('montessori-player-back'))",null);
    }
    @Override public void onBackPressed() {
        if (viewer == null) { super.onBackPressed(); return; }
        viewer.evaluateJavascript("window.dispatchEvent(new Event('montessori-back',{cancelable:true}))", result -> {
            if ("true".equals(result)) showPairing();
        });
    }
    @Override protected void onPause() {
        if (viewer != null) {viewer.evaluateJavascript("document.querySelector('video')?.pause()", null); viewer.onPause();}
        super.onPause();
    }
    @Override protected void onResume() {super.onResume(); if (viewer != null) viewer.onResume();}
    @Override protected void onDestroy() {pairingGeneration++;stopDiscovery();destroyViewer();trustWork.shutdownNow(); super.onDestroy();}
}
