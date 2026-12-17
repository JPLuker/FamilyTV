package com.jpluker.montessori;

import android.content.Intent;
import android.net.Uri;
import android.view.ViewGroup;
import android.webkit.WebView;
import org.junit.Test;
import org.junit.runner.RunWith;
import org.robolectric.Robolectric;
import org.robolectric.RobolectricTestRunner;
import org.robolectric.RuntimeEnvironment;
import org.robolectric.annotation.Config;
import static org.junit.Assert.*;
import static org.robolectric.Shadows.shadowOf;

@RunWith(RobolectricTestRunner.class)
@Config(sdk = 34)
public class ParentActivityTest {
    private ParentActivity open(String server) {
        Intent intent = new Intent(RuntimeEnvironment.getApplication(), ParentActivity.class)
                .putExtra(ParentActivity.EXTRA_SERVER, server);
        return Robolectric.buildActivity(ParentActivity.class, intent).setup().get();
    }

    @Test public void dashboardOpensInsideTheApp() {
        String server = "https://montessori.example";
        ParentActivity activity = open(server);
        WebView dashboard = (WebView) ((ViewGroup) activity.findViewById(android.R.id.content)).getChildAt(0);
        assertEquals(server + "/?parent-mode=1", shadowOf(dashboard).getLastLoadedUrl());
        assertTrue(activity.sameServer(Uri.parse(server + "/api/facts")));
        assertFalse(activity.sameServer(Uri.parse("https://montessori.example.evil/")));
        assertFalse(activity.sameServer(Uri.parse("http://montessori.example/")));
    }

    @Test public void refusesAPlainHttpServer() {
        assertTrue(open("http://example.com").isFinishing());
    }
}
