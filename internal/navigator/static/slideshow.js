// Slideshow functionality
console.log('📁 slideshow.js loaded successfully');


let slideshowImages = [];
let currentSlideIndex = 0;
let slideshowInterval = null;
let slideshowFrequency = 0.1; // seconds
let isSlideshowPlaying = false;

function openSlideshow() {
    // Get original images from the current state
    const originalImagesContainer = document.querySelector('.original-images-container');
    
    if (!originalImagesContainer || originalImagesContainer.style.display === 'none') {
        alert('No original images available for slideshow');
        return;
    }
    
    const originalImages = document.querySelectorAll('.original-image');
    
    if (originalImages.length === 0) {
        alert('No original images found');
        return;
    }
    
    // Extract image sources
    slideshowImages = Array.from(originalImages).map(img => img.src);
    currentSlideIndex = 0;
    
    // Create popup window
    const popupWidth = 800;
    const popupHeight = 600;
    const left = (screen.width - popupWidth) / 2;
    const top = (screen.height - popupHeight) / 2;
    
    const popup = window.open('', 'slideshow', 
        `width=${popupWidth},height=${popupHeight},left=${left},top=${top},` +
        'menubar=no,toolbar=no,location=no,status=no,scrollbars=no,resizable=yes,addressbar=no'
    );
    
    if (popup) {
        
        
        // Create the slideshow HTML content
        const slideshowHTML = `<!DOCTYPE html>
<html>
<head>
    <title>Dynamic Comparison</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
            background: rgb(26, 26, 26);
            color: rgb(255, 255, 255);
            overflow: hidden;
            height: 100vh;
            display: flex;
            flex-direction: column;
        }
        
        .slideshow-container {
            flex: 1;
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            padding: 20px;
            position: relative;
        }
        
        .slideshow-image {
            max-width: 100%;
            max-height: 70vh;
            width: auto;
            height: auto;
            object-fit: contain;
            border-radius: 8px;
            box-shadow: 0 4px 20px rgba(0, 0, 0, 0.5);
        }
        
        .slideshow-info {
            display: flex;
            justify-content: space-between;
            align-items: center;
            width: 100%;
            padding: 15px 0 10px;
            border-top: 1px solid rgb(68, 68, 68);
            margin-top: 15px;
        }
        
        .slideshow-counter {
            color: rgb(0, 122, 204);
            font-weight: bold;
            font-size: 14px;
        }
        
        .slideshow-filename {
            color: rgb(204, 204, 204);
            font-size: 12px;
            max-width: 60%;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }
        
        .slideshow-controls {
            background: rgb(42, 42, 42);
            border-top: 1px solid rgb(68, 68, 68);
            padding: 15px 20px;
            display: flex;
            align-items: center;
            gap: 12px;
            flex-wrap: wrap;
        }
        
        .slideshow-control-btn {
            background: rgb(58, 58, 58);
            border: 1px solid rgb(85, 85, 85);
            border-radius: 6px;
            color: white;
            padding: 8px 12px;
            cursor: pointer;
            font-size: 12px;
            display: flex;
            align-items: center;
            gap: 6px;
            transition: all 0.2s ease;
            min-width: 80px;
            justify-content: center;
        }
        
        .slideshow-control-btn:hover {
            background: rgb(74, 74, 74);
            border-color: rgb(102, 102, 102);
            transform: translateY(-1px);
        }
        
        .slideshow-control-btn:active {
            transform: translateY(0);
        }
        
        .slideshow-control-btn:disabled {
            opacity: 0.6;
            cursor: not-allowed;
            transform: none;
        }
        
        .slideshow-control-btn:disabled:hover {
            background: rgb(58, 58, 58);
            border-color: rgb(85, 85, 85);
            transform: none;
        }
        
        .frequency-controls {
            display: flex;
            align-items: center;
            gap: 8px;
            margin-left: auto;
            background: rgb(51, 51, 51);
            padding: 8px 12px;
            border-radius: 6px;
            border: 1px solid rgb(68, 68, 68);
        }
        
        .frequency-controls label {
            color: rgb(204, 204, 204);
            font-size: 12px;
            font-weight: 500;
        }
        
        #frequency-slider {
            width: 100px;
            height: 4px;
            background: rgb(68, 68, 68);
            border-radius: 2px;
            outline: none;
            cursor: pointer;
        }
        
        #frequency-slider::-webkit-slider-thumb {
            appearance: none;
            width: 16px;
            height: 16px;
            background: rgb(0, 122, 204);
            border-radius: 50%;
            cursor: pointer;
            transition: all 0.2s ease;
        }
        
        #frequency-slider::-webkit-slider-thumb:hover {
            background: rgb(0, 153, 255);
            transform: scale(1.1);
        }
        
        #frequency-slider::-moz-range-thumb {
            width: 16px;
            height: 16px;
            background: rgb(0, 122, 204);
            border-radius: 50%;
            border: none;
            cursor: pointer;
            transition: all 0.2s ease;
        }
        
        #frequency-slider::-moz-range-thumb:hover {
            background: rgb(0, 153, 255);
            transform: scale(1.1);
        }
        
        #frequency-display {
            color: rgb(0, 122, 204);
            font-size: 12px;
            font-weight: bold;
            min-width: 40px;
            text-align: center;
        }
    </style>
</head>
<body>
    <div class="slideshow-container">
        <img id="slideshow-image" class="slideshow-image" alt="Slideshow Image">
        <div class="slideshow-info">
            <span id="slideshow-counter" class="slideshow-counter">1 / 2</span>
            <span id="slideshow-filename" class="slideshow-filename">Image name</span>
        </div>
    </div>
    <div class="slideshow-controls">
        <button class="slideshow-control-btn" onclick="toggleSlideshow()" id="play-pause-btn">
            <span id="play-pause-icon">⏸️</span>
            <span id="play-pause-text">Pause</span>
        </button>
        <button class="slideshow-control-btn" onclick="exportGIF()" id="export-gif-btn">
            <span id="export-gif-icon">🎬</span>
            <span id="export-gif-text">Export GIF</span>
        </button>
        <div class="frequency-controls">
            <label for="frequency-slider">Speed:</label>
            <input type="range" id="frequency-slider" min="0.1" max="1" step="0.1" value="0.1" onchange="updateFrequency()">
            <span id="frequency-display">0.1s</span>
        </div>
    </div>
    
    <script src="https://cdn.jsdelivr.net/npm/gif.js@0.2.0/dist/gif.min.js"></script>
    <script>
        // Slideshow functionality
        let slideshowImages = ${JSON.stringify(slideshowImages)};
        let currentSlideIndex = 0;
        let slideshowInterval = null;
        let slideshowFrequency = 0.1; // seconds
        let isSlideshowPlaying = false;
        
        function startSlideshow() {
            if (slideshowImages.length <= 1) return;
            
            isSlideshowPlaying = true;
            updatePlayPauseButton();
            
            slideshowInterval = setInterval(() => {
                nextSlide();
            }, slideshowFrequency * 1000);
        }
        
        function stopSlideshow() {
            isSlideshowPlaying = false;
            updatePlayPauseButton();
            
            if (slideshowInterval) {
                clearInterval(slideshowInterval);
                slideshowInterval = null;
            }
        }
        
        function toggleSlideshow() {
            if (isSlideshowPlaying) {
                stopSlideshow();
            } else {
                startSlideshow();
            }
        }
        
        function nextSlide() {
            if (slideshowImages.length === 0) return;
            
            currentSlideIndex = (currentSlideIndex + 1) % slideshowImages.length;
            updateSlideshowDisplay();
        }
        
        function updateSlideshowDisplay() {
            if (slideshowImages.length === 0) return;
            
            const slideshowImage = document.getElementById('slideshow-image');
            const slideshowCounter = document.getElementById('slideshow-counter');
            const slideshowFilename = document.getElementById('slideshow-filename');
            
            if (slideshowImage) {
                slideshowImage.src = slideshowImages[currentSlideIndex];
            }
            
            if (slideshowCounter) {
                slideshowCounter.textContent = \`\${currentSlideIndex + 1} / \${slideshowImages.length}\`;
            }
            
            if (slideshowFilename) {
                // Extract filename from URL
                const url = new URL(slideshowImages[currentSlideIndex]);
                const filename = url.pathname.split('/').pop();
                slideshowFilename.textContent = filename;
            }
        }
        
        function updatePlayPauseButton() {
            const playPauseIcon = document.getElementById('play-pause-icon');
            const playPauseText = document.getElementById('play-pause-text');
            
            if (playPauseIcon && playPauseText) {
                if (isSlideshowPlaying) {
                    playPauseIcon.textContent = '⏸️';
                    playPauseText.textContent = 'Pause';
                } else {
                    playPauseIcon.textContent = '▶️';
                    playPauseText.textContent = 'Play';
                }
            }
        }
        
        function updateFrequency() {
            const slider = document.getElementById('frequency-slider');
            const display = document.getElementById('frequency-display');
            
            if (slider && display) {
                slideshowFrequency = parseFloat(slider.value);
                display.textContent = \`\${slideshowFrequency}s\`;
                
                // Restart slideshow with new frequency if it's playing
                if (isSlideshowPlaying) {
                    stopSlideshow();
                    startSlideshow();
                }
            }
        }
        
        async function exportGIF() {
            if (slideshowImages.length === 0) {
                alert('No images to export');
                return;
            }
            
            const exportBtn = document.getElementById('export-gif-btn');
            const exportIcon = document.getElementById('export-gif-icon');
            const exportText = document.getElementById('export-gif-text');
            
            // Update button to show processing
            exportBtn.disabled = true;
            exportIcon.textContent = '⏳';
            exportText.textContent = 'Creating...';
            
            try {
                // Create a new GIF instance
                const gif = new GIF({
                    workers: 2,
                    quality: 10,
                    width: 800,
                    height: 600,
                    workerScript: '/static/gif.worker.js'
                });
                
                // Load and add each image to the GIF
                for (let i = 0; i < slideshowImages.length; i++) {
                    const img = new Image();
                    img.crossOrigin = 'anonymous';
                    
                    await new Promise((resolve, reject) => {
                        img.onload = () => {
                            // Create a canvas to resize the image
                            const canvas = document.createElement('canvas');
                            const ctx = canvas.getContext('2d');
                            canvas.width = 800;
                            canvas.height = 600;
                            
                            // Draw the image scaled to fit
                            ctx.drawImage(img, 0, 0, 800, 600);
                            
                            // Add frame to GIF with the user-defined delay
                            gif.addFrame(canvas, {delay: slideshowFrequency * 1000});
                            resolve();
                        };
                        img.onerror = reject;
                        img.src = slideshowImages[i];
                    });
                }
                
                // Render the GIF
                gif.on('finished', function(blob) {
                    // Create download link
                    const url = URL.createObjectURL(blob);
                    const a = document.createElement('a');
                    a.href = url;
                    a.download = \`slideshow_\${new Date().toISOString().slice(0, 19).replace(/:/g, '-')}.gif\`;
                    document.body.appendChild(a);
                    a.click();
                    document.body.removeChild(a);
                    URL.revokeObjectURL(url);
                    
                    // Reset button
                    exportBtn.disabled = false;
                    exportIcon.textContent = '🎬';
                    exportText.textContent = 'Export GIF';
                });
                
                gif.render();
                
            } catch (error) {
                console.error('Error creating GIF:', error);
                alert('Error creating GIF: ' + error.message);
                
                // Reset button
                exportBtn.disabled = false;
                exportIcon.textContent = '🎬';
                exportText.textContent = 'Export GIF';
            }
        }
        
        
        // Keyboard navigation
        document.addEventListener('keydown', function(e) {
            switch(e.key) {
                case 'Escape':
                    e.preventDefault();
                    window.close();
                    break;
                case ' ':
                    e.preventDefault();
                    toggleSlideshow();
                    break;
            }
        });
        
        // Initialize slideshow
        updateSlideshowDisplay();
        startSlideshow();
    </script>
</body>
</html>`;
        
        popup.document.write(slideshowHTML);
        popup.document.close();
    }
}
