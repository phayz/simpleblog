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

    function updateToggleIcon(name) {
        var btn = document.getElementById('theme-toggle');
        if (btn) {
            btn.textContent = name === 'modern' ? '\u2600\uFE0F' : '\uD83C\uDF19';
            btn.setAttribute('aria-label', name === 'modern' ? 'Switch to light mode' : 'Switch to dark mode');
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