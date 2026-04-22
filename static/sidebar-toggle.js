(function() {
    'use strict';

    var STORAGE_KEY = 'blog-sidebar-hidden';

    function getSidebarHidden() {
        return localStorage.getItem(STORAGE_KEY) === 'true';
    }

    function setSidebarHidden(hidden) {
        var layout = document.querySelector('.main-layout');
        if (layout) {
            if (hidden) {
                layout.classList.add('sidebar-hidden');
            } else {
                layout.classList.remove('sidebar-hidden');
            }
        }
        localStorage.setItem(STORAGE_KEY, hidden);
        updateToggleIcon(hidden);
    }

    function toggleSidebar() {
        var hidden = !getSidebarHidden();
        setSidebarHidden(hidden);
    }

    var SIDEBAR_SVG = '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="2" ry="2"></rect><line x1="15" y1="3" x2="15" y2="21"></line></svg>';

    function updateToggleIcon(hidden) {
        var btn = document.getElementById('sidebar-toggle');
        if (btn) {
            btn.innerHTML = SIDEBAR_SVG;
            btn.style.opacity = hidden ? '0.5' : '1';
            var label = hidden ? 'Show sidebar' : 'Hide sidebar';
            btn.setAttribute('aria-label', label);
            btn.setAttribute('title', label);
        }
    }

    function init() {
        var btn = document.getElementById('sidebar-toggle');
        if (btn) {
            btn.addEventListener('click', toggleSidebar);
            var isHidden = getSidebarHidden();
            if (isHidden) {
                setSidebarHidden(true);
            } else {
                updateToggleIcon(false);
            }
        }
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', init);
    } else {
        init();
    }
})();