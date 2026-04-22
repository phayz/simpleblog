(function() {
    'use strict';

    var STORAGE_KEY = 'blog-theme';

    function getPreferredTheme() {
        var saved = localStorage.getItem(STORAGE_KEY);
        if (saved) {
            return saved;
        }
        if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) {
            return 'modern';
        }
        return 'default';
    }

    function setTheme(name) {
        document.body.setAttribute('data-theme', name);
        localStorage.setItem(STORAGE_KEY, name);
        updateToggleIcon(name);
    }

    function toggleTheme() {
        var current = document.body.getAttribute('data-theme') || 'default';
        var next = current === 'default' ? 'modern' : 'default';
        setTheme(next);
    }

    var SUN_SVG = '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"></circle><line x1="12" y1="1" x2="12" y2="3"></line><line x1="12" y1="21" x2="12" y2="23"></line><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line><line x1="1" y1="12" x2="3" y2="12"></line><line x1="21" y1="12" x2="23" y2="12"></line><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line></svg>';
    var MOON_SVG = '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path></svg>';

    function updateToggleIcon(name) {
        var btn = document.getElementById('theme-toggle');
        if (btn) {
            btn.innerHTML = name === 'modern' ? SUN_SVG : MOON_SVG;
            var label = name === 'modern' ? 'Switch to light mode' : 'Switch to dark mode';
            btn.setAttribute('aria-label', label);
            btn.setAttribute('title', label);
        }
    }

    var theme = getPreferredTheme();
    document.body.setAttribute('data-theme', theme);
    updateToggleIcon(theme);

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function() {
            var btn = document.getElementById('theme-toggle');
            if (btn) {
                btn.addEventListener('click', toggleTheme);
            }
        });
    } else {
        var btn = document.getElementById('theme-toggle');
        if (btn) {
            btn.addEventListener('click', toggleTheme);
        }
    }
})();