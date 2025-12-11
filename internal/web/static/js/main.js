// Main JavaScript for e621 Locator

// Lazy loading for images (if IntersectionObserver not supported by browser, images will load normally)
if ('IntersectionObserver' in window) {
    const imageObserver = new IntersectionObserver((entries, observer) => {
        entries.forEach(entry => {
            if (entry.isIntersecting) {
                const img = entry.target;
                img.src = img.dataset.src || img.src;
                img.classList.add('loaded');
                observer.unobserve(img);
            }
        });
    });

    document.querySelectorAll('img[loading="lazy"]').forEach(img => {
        imageObserver.observe(img);
    });
}

// Add keyboard navigation for gallery
document.addEventListener('keydown', (e) => {
    if (e.key === 'ArrowLeft') {
        const prevLink = document.querySelector('.pagination a[href*="PrevPage"]');
        if (prevLink) prevLink.click();
    } else if (e.key === 'ArrowRight') {
        const nextLink = document.querySelector('.pagination a[href*="NextPage"]');
        if (nextLink) nextLink.click();
    }
});

// Focus search input on '/' key
document.addEventListener('keydown', (e) => {
    if (e.key === '/' && e.target.tagName !== 'INPUT' && e.target.tagName !== 'TEXTAREA') {
        e.preventDefault();
        const searchInput = document.querySelector('.search-input');
        if (searchInput) {
            searchInput.focus();
        }
    }
});

console.log('e621 Locator - UI loaded');
