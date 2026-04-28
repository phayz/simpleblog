(function() {
    'use strict';

    let searchIndex = null;
    const searchInput = document.getElementById('search-input');
    const searchResults = document.getElementById('search-results');

    if (!searchInput || !searchResults) return;

    async function loadIndex() {
        if (searchIndex) return;
        try {
            // Build base URL from the stylesheet link
            var baseURL = '';
            var linkEl = document.getElementById('theme-stylesheet');
            if (linkEl) {
                var href = linkEl.getAttribute('href');
                // Extract base path from stylesheet href (e.g., /myblog/themes/light.css -> /myblog/)
                var match = href.match(/^(\/[^\/]*\/)/);
                if (match) {
                    baseURL = match[1];
                }
            }
            var searchPath = baseURL ? baseURL + 'search.json' : 'search.json';
            const response = await fetch(searchPath);
            searchIndex = await response.json();
        } catch (e) {
            console.error('Failed to load search index:', e);
        }
    }

    function escapeHTML(str) {
        const div = document.createElement('div');
        div.textContent = str;
        return div.innerHTML;
    }

    function formatDate(dateStr) {
        const date = new Date(dateStr);
        return date.toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' });
    }

    function search(query) {
        if (!searchIndex || !query.trim()) {
            searchResults.innerHTML = '';
            return;
        }

        const terms = query.toLowerCase().split(/\s+/);
        const results = searchIndex.posts.filter(post => {
            const text = (post.title + ' ' + post.description + ' ' + post.tags.join(' ')).toLowerCase();
            return terms.every(term => text.includes(term));
        }).slice(0, 10);

        if (results.length === 0) {
            searchResults.innerHTML = '<p>No results found</p>';
            return;
        }

        searchResults.innerHTML = results.map(post => `
            <a href="/posts/${post.slug}.html">
                <strong>${escapeHTML(post.title)}</strong>
                <small>${formatDate(post.date)}</small>
            </a>
        `).join('');
    }

    let debounceTimer;
    searchInput.addEventListener('input', () => {
        clearTimeout(debounceTimer);
        debounceTimer = setTimeout(() => {
            loadIndex().then(() => search(searchInput.value));
        }, 150);
    });

    searchInput.addEventListener('focus', () => {
        loadIndex().then(() => search(searchInput.value));
    });
})();