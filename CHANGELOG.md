1. Search Engine & HTML Stripper Optimizations

   Highly Optimized HTML Stripper: Rewrote stripHTML in `src/search/search.go`
   to run in O(N)
   time with minimal allocations. Rather than converting the buffer to a string and splitting it into a slice via strings.Fields and strings.Join, it now uses a state machine to write tokens and spaces directly into a pre-allocated builder.

1. Search Filter Caching: Updated the backend Filter struct in `src/search/search.go`
   to pre-calculate and cache combined lowercased text (title + description + tags) at construction time, avoiding multiple strings concatenation and strings.ToLower() allocations during each search query.

1. Comprehensive Testing: Created `src/search/search_test.go` to verify the new HTML stripper and the search filter with various edge cases.

3. Binary Size Reduction

   Symbols Stripping: Updated `src/build-blog-binaries.sh`
   to compile Go code with -ldflags="-s -w" to strip DWARF debugging tables and symbol information.
   Rebuilt Binaries: Executed the build script to regenerate the executables, resulting in a ~33% file size reduction:
   `blog-darwin-arm64`: Reduced from 13.5 MB to 8.9 MB.
   `blog-linux-amd64`: Reduced from 14.0 MB to 9.4 MB.

4. Log Performance Reporting Polish

   Precise Build Timers: Polished `src/main.go`
   to display sub-second generation durations in precise values (e.g., 8.55ms) instead of rounding down to 0 s.

5. Client-Side Search Caching & Pre-computation

   Modified file `static/search.js`

   Optimization: When fetching the search index via loadIndex(), we now pre-compute a single _searchText property containing the combined lowercased title + description + tags for each post.
   Result: This completely avoids repeating string concatenations, array joins, and lowercasing operations on every keystroke during typing in 
   search(query), ensuring a highly responsive instant search experience on slower mobile devices.

6. Static Asset Size Reduction

   Modified file `static/favicon.ico`

   Optimization: Replaced the heavy multi-resolution 370KB icon with an optimized 256x256 icon generated directly from the master logo PNG using macOS's built-in image processor (sips).
   Result: The file size has been reduced to 40KB (an 89% file size savings) while retaining perfect crispness on high-DPI (retina) screens.