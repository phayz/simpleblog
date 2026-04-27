(function() {
    'use strict';

    let searchIndex = null;
    const searchInput = document.getElementById('search-input');
    const searchResults = document.getElementById('search-results');

    if (!searchInput || !searchResults) return;

    async function loadIndex() {
        if (searchIndex) return;
        try {
            const response = await fetch('/search.json');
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