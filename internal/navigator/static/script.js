// Global variables
let currentIndex = 0;
let totalImages = 0;
let currentImage = '';
let viewMode = 'diffs';
let annotationsEnabled = false;
let currentTool = 'rectangle';

// Custom annotation system variables
let isDrawing = false;
let startX = 0;
let startY = 0;
let currentAnnotations = [];
let annotationCanvas = null;
let annotationCtx = null;

// Helper function to update page content without reloading
function updatePageContent(state) {
    // Update global variables
    currentIndex = state.current_index;
    totalImages = state.total_images;
    currentImage = state.current_image;
    viewMode = state.view_mode;
    
    // Update progress bar
    const progressNumbers = document.querySelector('.progress-numbers');
    if (progressNumbers) {
        progressNumbers.textContent = `${currentIndex + 1} / ${totalImages}`;
    }
    
    const progressBar = document.querySelector('.progress-bar');
    if (progressBar) {
        const percentage = totalImages > 0 ? (currentIndex * 100 / totalImages) : 0;
        progressBar.style.width = `${percentage}%`;
    }
    
    // Update main image and filename
    const mainImage = document.getElementById('main-image');
    const filenameDiv = document.querySelector('.filename');
    
    if (mainImage && currentImage) {
        mainImage.src = `/image/${currentImage}`;
        mainImage.alt = currentImage;
    }
    
    if (filenameDiv) {
        filenameDiv.textContent = currentImage;
    }
    
    // Update original images if they exist
    const originalImagesContainer = document.querySelector('.original-images-container');
    if (originalImagesContainer) {
        if (state.is_diff_image && state.original_images && state.original_images.length > 0) {
            const originalImagesRow = originalImagesContainer.querySelector('.original-images-row');
            if (originalImagesRow) {
                originalImagesRow.innerHTML = '';
                
                // Add first original image
                if (state.original_images[0]) {
                    const wrapper1 = document.createElement('div');
                    wrapper1.className = 'original-image-wrapper';
                    wrapper1.innerHTML = `<img src="/image/${state.original_images[0]}" alt="${state.original_images[0]}" class="original-image" onclick="openBorderlessWindow('/image/${state.original_images[0]}')" title="Click to zoom">`;
                    originalImagesRow.appendChild(wrapper1);
                }
                
                // Add slideshow button between images
                const slideshowWrapper = document.createElement('div');
                slideshowWrapper.className = 'slideshow-trigger-wrapper';
                slideshowWrapper.innerHTML = `
                    <button class="slideshow-trigger-btn" onclick="console.log('🔄 Button clicked'); openSlideshow();" title="Play dynamic comparison of original images">
                        <span class="slideshow-icon">🔄</span>
                    </button>
                `;
                originalImagesRow.appendChild(slideshowWrapper);
                
                // Add second original image if it exists
                if (state.original_images[1]) {
                    const wrapper2 = document.createElement('div');
                    wrapper2.className = 'original-image-wrapper';
                    wrapper2.innerHTML = `<img src="/image/${state.original_images[1]}" alt="${state.original_images[1]}" class="original-image" onclick="openBorderlessWindow('/image/${state.original_images[1]}')" title="Click to zoom">`;
                    originalImagesRow.appendChild(wrapper2);
                }
            }
            originalImagesContainer.style.display = 'block';
        } else {
            originalImagesContainer.style.display = 'none';
        }
    }
    
    // Update navigation buttons state
    updateNavigationButtons();
    
    // Reload annotations for the new image
    if (currentImage) {
        loadAnnotationsForCurrentImage();
    }
    
    // Check bookmark status for the new image
    checkBookmarkStatus();
}

// Function to update all navigation button states
function updateNavigationButtons() {
    // Get all navigation buttons and update their state based on current position
    const allNavButtons = document.querySelectorAll('.navigation');
    
    console.log(`🔄 Updating navigation buttons: currentIndex=${currentIndex}, totalImages=${totalImages}`);
    
    allNavButtons.forEach(btn => {
        const isBeginning = btn.classList.contains('nav-beginning');
        const isEnd = btn.classList.contains('nav-end');
        const isNormal = btn.classList.contains('nav-normal');
        const isHundred = btn.classList.contains('nav-hundred');
        const isAnnotated = btn.classList.contains('nav-annotated');
        const isCard = btn.classList.contains('nav-card');
        
        // Check if it's a left-side button (previous/backward navigation)
        const isLeftSide = btn.closest('.nav-left-table') !== null;
        
        let shouldDisable = false;
        let reason = '';
        
        if (isBeginning) {
            // Beginning button: disabled when at index 0
            shouldDisable = currentIndex === 0;
            reason = shouldDisable ? 'at beginning' : 'can go to beginning';
        } else if (isEnd) {
            // End button: disabled when at the last image
            shouldDisable = currentIndex === totalImages - 1;
            reason = shouldDisable ? 'at end' : 'can go to end';
        } else if (isNormal) {
            if (isLeftSide) {
                // Previous button: disabled when at index 0
                shouldDisable = currentIndex === 0;
                reason = shouldDisable ? 'at beginning' : 'can go previous';
            } else {
                // Next button: disabled when at the last image
                shouldDisable = currentIndex === totalImages - 1;
                reason = shouldDisable ? 'at end' : 'can go next';
            }
        } else if (isHundred) {
            if (isLeftSide) {
                // -100 button: disabled when less than 100 images to go back
                shouldDisable = currentIndex < 100;
                reason = shouldDisable ? `only ${currentIndex} images to go back` : 'can go back 100';
            } else {
                // +100 button: disabled when less than 100 images to go forward
                shouldDisable = currentIndex >= totalImages - 100;
                reason = shouldDisable ? `only ${totalImages - currentIndex - 1} images remaining` : 'can go forward 100';
            }
        } else if (isAnnotated) {
            // Annotated navigation buttons are always enabled
            shouldDisable = false;
            reason = 'annotated navigation always enabled';
        } else if (isCard) {
            // Card navigation buttons are always enabled (they will find the next/previous card)
            shouldDisable = false;
            reason = 'card navigation always enabled';
        }
        
        btn.disabled = shouldDisable;
        
        // Log button state changes for debugging
        const buttonType = isBeginning ? 'beginning' : isEnd ? 'end' : isNormal ? 'normal' : isHundred ? 'hundred' : isAnnotated ? 'annotated' : isCard ? 'card' : 'unknown';
        const side = isLeftSide ? 'left' : 'right';
        console.log(`  ${side} ${buttonType}: ${shouldDisable ? 'DISABLED' : 'ENABLED'} (${reason})`);
    });
}

// Helper function to make navigation API calls and update content
function navigateAndUpdate(apiEndpoint, method = 'POST', body = null) {
    const options = {
        method: method,
        headers: { 'Content-Type': 'application/json' }
    };
    
    if (body) {
        options.body = JSON.stringify(body);
    }
    
    return fetch(apiEndpoint, options)
        .then(response => {
            if (response.ok) {
                // Fetch the updated state
                return fetch('/api/current-state');
            } else {
                throw new Error(`Navigation failed: ${response.status}`);
            }
        })
        .then(response => response.json())
        .then(state => {
            updatePageContent(state);
        })
        .catch(error => {
            console.error('Navigation error:', error);
        });
}


// Navigation functions
function nextImage() {
    if (currentIndex < totalImages - 1) {
        navigateAndUpdate('/api/next');
    }
}

function previousImage() {
    if (currentIndex > 0) {
        navigateAndUpdate('/api/prev');
    }
}

function nextAnnotatedImage() {
    navigateAndUpdate('/api/next-annotated');
}

function previousAnnotatedImage() {
    navigateAndUpdate('/api/prev-annotated');
}

function nextHundredImages() {
    navigateAndUpdate('/api/next-hundred');
}

function previousHundredImages() {
    navigateAndUpdate('/api/prev-hundred');
}

function goToBeginning() {
    navigateAndUpdate('/api/beginning');
}

function goToEnd() {
    navigateAndUpdate('/api/end');
}

function nextCard() {
    navigateAndUpdate('/api/next-card');
}

function previousCard() {
    navigateAndUpdate('/api/prev-card');
}

function goToImage(filename) {
    // Store current scroll position
    const sidebar = document.querySelector('.sidebar');
    const scrollPosition = sidebar.scrollTop;
    
    navigateAndUpdate('/api/goto', 'POST', { filename: filename })
        .then(() => {
            // Restore scroll position after navigation
            if (sidebar) {
                sidebar.scrollTop = scrollPosition;
            }
        });
}

function goToFilename() {
    const filenameInput = document.getElementById('filename-input');
    if (!filenameInput) return;
    
    const filename = filenameInput.value.trim();
    if (!filename) {
        alert('Please enter a card filename');
        filenameInput.focus();
        return;
    }
    
    // Add .png extension if not present
    let fullFilename = filename;
    if (!filename.toLowerCase().endsWith('.png')) {
        fullFilename = filename + '.png';
    }
    
    // Clear the input field
    filenameInput.value = '';
    
    // Navigate to the image
    goToImage(fullFilename);
}

function handleFilenameInputKeypress(event) {
    if (event.key === 'Enter') {
        goToFilename();
    }
}

function showBookmarkInput() {
    const bookmarkDisplay = document.getElementById('bookmark-display');
    const bookmarkInputContainer = document.getElementById('bookmark-input-container');
    const reasonInput = document.getElementById('bookmark-reason');
    const saveButton = document.getElementById('bookmark-save');
    const mainContent = document.querySelector('.main-content');
    
    // Check if currently bookmarked
    if (bookmarkDisplay.style.display !== 'none') {
        // Remove bookmark
        fetch('/api/bookmark/remove', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ filename: currentImage })
        }).then(response => {
            if (response.ok) {
                bookmarkDisplay.style.display = 'none';
                bookmarkInputContainer.style.display = 'flex';
                mainContent.classList.remove('bookmarked');
                reasonInput.style.display = 'none';
                saveButton.style.display = 'none';
                reasonInput.value = '';
                loadBookmarks(); // Refresh bookmark list
            }
        }).catch(error => console.error('Error removing bookmark:', error));
    } else {
        // Show reason input and save button
        reasonInput.style.display = 'inline-block';
        saveButton.style.display = 'inline-block';
        reasonInput.focus();
    }
}

function saveBookmark() {
    const bookmarkDisplay = document.getElementById('bookmark-display');
    const bookmarkInputContainer = document.getElementById('bookmark-input-container');
    const reasonInput = document.getElementById('bookmark-reason');
    const saveButton = document.getElementById('bookmark-save');
    const mainContent = document.querySelector('.main-content');
    const reason = reasonInput.value.trim();
    
    if (!reason) {
        alert('Please enter a reason for bookmarking this image');
        reasonInput.focus();
        return;
    }
    
    // Add bookmark
    fetch('/api/bookmark/add', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ 
            filename: currentImage, 
            reason: reason 
        })
    }).then(response => {
        if (response.ok) {
            // Show bookmark display with reason
            bookmarkDisplay.style.display = 'flex';
            bookmarkInputContainer.style.display = 'none';
            mainContent.classList.add('bookmarked');
            
            // Update the reason text
            const reasonText = document.getElementById('bookmark-reason-text');
            reasonText.textContent = reason;
            
            reasonInput.style.display = 'none';
            saveButton.style.display = 'none';
            reasonInput.value = '';
            loadBookmarks(); // Refresh bookmark list
        }
    }).catch(error => console.error('Error adding bookmark:', error));
}

function switchMode() {
    const newMode = viewMode === 'diffs' ? 'originals' : 'diffs';
    fetch('/api/switch-mode', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ mode: newMode })
    }).then(() => {
        location.reload();
        // Note: loadAnnotatedImages() and loadBookmarks() will be called again after reload
    });
}

// Annotation tool selection
function selectTool(tool) {
    console.log('selectTool called with:', tool);
    currentTool = tool;
    
    // Update button states
    document.querySelectorAll('.tool-btn').forEach(btn => {
        btn.classList.remove('active');
    });
    document.getElementById('tool-' + tool).classList.add('active');
    
    // Update cursor based on tool
    updateCursor();
}

function updateCursor() {
    const image = document.getElementById('main-image');
    if (!image) return;
    
    switch(currentTool) {
        case 'pointer':
            image.style.cursor = 'pointer';
            break;
        case 'rectangle':
            image.style.cursor = 'crosshair';
            break;
        case 'arrow':
            image.style.cursor = 'crosshair';
            break;
        default:
            image.style.cursor = 'default';
    }
}

function initializeAnnotations() {
    console.log('initializeAnnotations called');
    const image = document.getElementById('main-image');
    if (!image) {
        console.log('Main image not found, retrying in 100ms');
        setTimeout(initializeAnnotations, 100);
        return;
    }

    console.log('Image found:', image);

    // Wait for image to be fully loaded
    if (!image.complete || image.naturalWidth === 0) {
        console.log('Image not fully loaded, waiting...', {
            complete: image.complete,
            naturalWidth: image.naturalWidth,
            naturalHeight: image.naturalHeight
        });
        image.onload = () => {
            console.log('Image loaded, initializing annotations');
            initializeAnnotations();
        };
        return;
    }

    console.log('Image is ready, initializing custom annotation system');

    // Create annotation canvas overlay
    createAnnotationCanvas(image);
    
    // Add event listeners
    image.addEventListener('mousedown', (e) => {
        console.log('Mouse down event on image');
        e.preventDefault(); // Prevent default drag behavior
        startDrawing(e);
    });
    image.addEventListener('mousemove', (e) => {
        if (isDrawing) {
            console.log('Mouse move event while drawing');
            e.preventDefault(); // Prevent default drag behavior
            draw(e);
        }
    });
    image.addEventListener('mouseup', (e) => {
        console.log('Mouse up event on image');
        e.preventDefault(); // Prevent default drag behavior
        stopDrawing(e);
    });
    image.addEventListener('mouseleave', (e) => {
        console.log('Mouse leave event on image');
        e.preventDefault(); // Prevent default drag behavior
        stopDrawing(e);
    });
    
    // Prevent image dragging entirely
    image.draggable = false;
    image.addEventListener('dragstart', (e) => {
        e.preventDefault();
        return false;
    });

    console.log('Event listeners added to image');

    // Load existing annotations
    loadAnnotations();
    
    updateCursor();
    annotationsEnabled = true;
    console.log('Annotations enabled:', annotationsEnabled);
}

function createAnnotationCanvas(image) {
    // Remove existing canvas if any
    const existingCanvas = document.getElementById('annotation-canvas');
    if (existingCanvas) {
        existingCanvas.remove();
    }

    // Create canvas overlay
    annotationCanvas = document.createElement('canvas');
    annotationCanvas.id = 'annotation-canvas';
    annotationCanvas.style.position = 'absolute';
    annotationCanvas.style.pointerEvents = 'none'; // Don't block mouse events
    annotationCanvas.style.zIndex = '10';
    // annotationCanvas.style.border = '1px solid red'; // Debug border removed
    
    // Set canvas size to match image
    const rect = image.getBoundingClientRect();
    annotationCanvas.width = image.naturalWidth;
    annotationCanvas.height = image.naturalHeight;
    annotationCanvas.style.width = rect.width + 'px';
    annotationCanvas.style.height = rect.height + 'px';
    
    // Position canvas exactly over the main image by wrapping it in a positioned container
    const imageWrapper = image.parentNode;
    if (imageWrapper) {
        // Create a positioned wrapper specifically for the main image and its canvas
        const imageContainer = document.createElement('div');
        imageContainer.style.position = 'relative';
        imageContainer.style.display = 'inline-block';
        
        // Insert the container before the image
        imageWrapper.insertBefore(imageContainer, image);
        // Move the image into the container
        imageContainer.appendChild(image);
        
        // Now position the canvas relative to the image container
        annotationCanvas.style.top = '0px';
        annotationCanvas.style.left = '0px';
    }
    
    annotationCtx = annotationCanvas.getContext('2d');
    
    // Insert canvas after the image
    image.parentNode.insertBefore(annotationCanvas, image.nextSibling);
    
    console.log('Canvas created:', {
        width: annotationCanvas.width,
        height: annotationCanvas.height,
        styleWidth: annotationCanvas.style.width,
        styleHeight: annotationCanvas.style.height,
        imageRect: rect
    });
}

// Drawing functions
function startDrawing(e) {
    console.log('startDrawing called, annotationsEnabled:', annotationsEnabled, 'currentTool:', currentTool);
    if (!annotationsEnabled || currentTool === 'clear') return;
    
    // If pointer tool is selected, check for annotation clicks
    if (currentTool === 'pointer') {
        const rect = e.target.getBoundingClientRect();
        const scaleX = e.target.naturalWidth / rect.width;
        const scaleY = e.target.naturalHeight / rect.height;
        
        const clickX = (e.clientX - rect.left) * scaleX;
        const clickY = (e.clientY - rect.top) * scaleY;
        
        // Check if click is on any annotation
        const clickedAnnotation = findAnnotationAt(clickX, clickY);
        if (clickedAnnotation) {
            showAnnotationModal(clickedAnnotation);
            return;
        }
        return;
    }
    
    isDrawing = true;
    const rect = e.target.getBoundingClientRect();
    const scaleX = e.target.naturalWidth / rect.width;
    const scaleY = e.target.naturalHeight / rect.height;
    
    startX = (e.clientX - rect.left) * scaleX;
    startY = (e.clientY - rect.top) * scaleY;
    
    console.log('Drawing started at:', startX, startY);
}

function draw(e) {
    if (!isDrawing || !annotationCtx) return;
    
    const rect = e.target.getBoundingClientRect();
    const scaleX = e.target.naturalWidth / rect.width;
    const scaleY = e.target.naturalHeight / rect.height;
    
    const currentX = (e.clientX - rect.left) * scaleX;
    const currentY = (e.clientY - rect.top) * scaleY;
    
    // Clear canvas
    annotationCtx.clearRect(0, 0, annotationCanvas.width, annotationCanvas.height);
    
    // Redraw existing annotations
    redrawAnnotations();
    
    // Draw current annotation being created
    drawCurrentAnnotation(startX, startY, currentX, currentY);
}

function stopDrawing(e) {
    if (!isDrawing) return;
    
    isDrawing = false;
    
    const rect = e.target.getBoundingClientRect();
    const scaleX = e.target.naturalWidth / rect.width;
    const scaleY = e.target.naturalHeight / rect.height;
    
    const endX = (e.clientX - rect.left) * scaleX;
    const endY = (e.clientY - rect.top) * scaleY;
    
    // Only create annotation if there's significant movement
    if (Math.abs(endX - startX) > 5 || Math.abs(endY - startY) > 5) {
        createAnnotation(startX, startY, endX, endY);
    }
}

function drawCurrentAnnotation(x1, y1, x2, y2) {
    if (!annotationCtx) return;
    
    annotationCtx.strokeStyle = getToolColor();
    annotationCtx.lineWidth = 4;
    annotationCtx.setLineDash([5, 5]);
    
    switch(currentTool) {
        case 'rectangle':
            drawRectangle(x1, y1, x2, y2);
            break;
        case 'arrow':
            drawArrow(x1, y1, x2, y2);
            break;
    }
}

function drawRectangle(x1, y1, x2, y2) {
    const width = x2 - x1;
    const height = y2 - y1;
    annotationCtx.strokeRect(x1, y1, width, height);
}

function drawArrow(x1, y1, x2, y2) {
    console.log('Drawing arrow from', x1, y1, 'to', x2, y2);
    
    // Draw line from start to end with increased width
    annotationCtx.beginPath();
    annotationCtx.moveTo(x1, y1);
    annotationCtx.lineTo(x2, y2);
    annotationCtx.stroke();
    
    // Draw arrowhead at the end point (x2, y2) pointing in the direction of movement
    // The angle should point from (x1,y1) to (x2,y2)
    const angle = Math.atan2(y2 - y1, x2 - x1);
    const arrowLength = 20;
    const arrowAngle = Math.PI / 6;
    
    console.log('Arrow angle:', angle, 'degrees:', angle * 180 / Math.PI);
    
    // Calculate arrowhead points - they should extend backwards from the end point
    // The arrowhead should point in the direction of the line (from x1,y1 to x2,y2)
    const arrowX1 = x2 - arrowLength * Math.cos(angle - arrowAngle);
    const arrowY1 = y2 - arrowLength * Math.sin(angle - arrowAngle);
    const arrowX2 = x2 - arrowLength * Math.cos(angle + arrowAngle);
    const arrowY2 = y2 - arrowLength * Math.sin(angle + arrowAngle);
    
    console.log('Arrowhead points:', arrowX1, arrowY1, 'and', arrowX2, arrowY2);
    
    annotationCtx.beginPath();
    annotationCtx.moveTo(x2, y2);
    annotationCtx.lineTo(arrowX1, arrowY1);
    annotationCtx.moveTo(x2, y2);
    annotationCtx.lineTo(arrowX2, arrowY2);
    annotationCtx.stroke();
}


function getToolColor() {
    switch(currentTool) {
        case 'rectangle':
            return '#007acc';
        case 'arrow':
            return '#ffffff'; // White arrows
        default:
            return '#007acc';
    }
}

function createAnnotation(x1, y1, x2, y2) {
    let coords;
    
    if (currentTool === 'rectangle') {
        // For rectangles, normalize coordinates (min/max)
        coords = {
            x: Math.min(x1, x2),
            y: Math.min(y1, y2),
            width: Math.abs(x2 - x1),
            height: Math.abs(y2 - y1)
        };
    } else {
        // For arrows and delete marks, preserve original direction
        coords = {
            x1: x1,
            y1: y1,
            x2: x2,
            y2: y2
        };
    }
    
    // Prompt for description
    const description = prompt(`Enter description for ${currentTool} annotation:`);
    if (description === null) return; // User cancelled
    
    // Save annotation
    fetch('/api/annotations/add', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            filename: currentImage,
            annotation_type: currentTool,
            coordinates: JSON.stringify(coords),
            description: description,
            color: getToolColor()
        })
    }).then(() => {
        // Refresh annotated images list
        loadAnnotatedImages();
        // Reload annotations to show the new one
        loadAnnotations();
    }).catch(error => console.error('Error saving annotation:', error));
}

function loadAnnotationsForCurrentImage() {
    loadAnnotations();
}

function loadAnnotations() {
    if (!currentImage) return;

    fetch('/api/annotations?filename=' + encodeURIComponent(currentImage))
        .then(response => {
            if (!response.ok) {
                throw new Error('Network response was not ok');
            }
            return response.json();
        })
        .then(annotations => {
            console.log('Annotations response:', annotations, typeof annotations);
            if (!annotations || !Array.isArray(annotations)) {
                console.warn('No annotations found or invalid response format');
                currentAnnotations = [];
                redrawAnnotations();
                return;
            }
            
            currentAnnotations = annotations;
            redrawAnnotations();
        })
        .catch(error => {
            console.error('Error loading annotations:', error);
            currentAnnotations = [];
            redrawAnnotations();
        });
}

function redrawAnnotations() {
    if (!annotationCtx) return;
    
    console.log('Redrawing annotations:', currentAnnotations.length, 'annotations');
    
    // Clear canvas
    annotationCtx.clearRect(0, 0, annotationCanvas.width, annotationCanvas.height);
    
    // Draw all annotations
    currentAnnotations.forEach((annotation, index) => {
        try {
            const coords = JSON.parse(annotation.coordinates);
            console.log(`Drawing annotation ${index}:`, annotation.annotation_type, coords);
            drawSavedAnnotation(annotation.annotation_type, coords, annotation.color || getToolColor(), annotation.username, annotation.description);
        } catch (e) {
            console.error('Error drawing annotation:', e);
        }
    });
}

function drawSavedAnnotation(type, coords, color, username, description) {
    annotationCtx.strokeStyle = color;
    annotationCtx.lineWidth = 4;
    annotationCtx.setLineDash([]);
    
    switch(type) {
        case 'rectangle':
            annotationCtx.strokeRect(coords.x, coords.y, coords.width, coords.height);
            // Draw user initial and description on top of rectangle
            drawUserInitial(coords.x, coords.y - 5, username, description);
            break;
        case 'arrow':
            drawArrow(coords.x1, coords.y1, coords.x2, coords.y2);
            // Draw user initial and description at the start of the arrow
            drawUserInitial(coords.x1, coords.y1 - 5, username, description);
            break;
    }
}

function drawUserInitial(x, y, username, description) {
    if (!username) return;
    
    // Get the first character of the username and convert to uppercase
    const initial = username.charAt(0).toUpperCase();
    
    // Set text properties for user initial
    annotationCtx.font = 'bold 16px Arial';
    annotationCtx.fillStyle = '#000000'; // Black text
    annotationCtx.strokeStyle = '#ffffff'; // White outline
    annotationCtx.lineWidth = 2;
    annotationCtx.textAlign = 'center';
    annotationCtx.textBaseline = 'middle';
    
    // Draw white outline first
    annotationCtx.strokeText(initial, x, y);
    // Then draw black text on top
    annotationCtx.fillText(initial, x, y);
    
    // Draw description text below the initial
    if (description && description.trim()) {
        annotationCtx.font = '12px Arial';
        annotationCtx.fillStyle = '#ffffff'; // White text
        annotationCtx.strokeStyle = '#000000'; // Black outline
        annotationCtx.lineWidth = 3;
        annotationCtx.textAlign = 'center';
        annotationCtx.textBaseline = 'top';
        
        // Limit description length for display
        const maxLength = 20;
        const displayText = description.length > maxLength ? 
            description.substring(0, maxLength) + '...' : description;
        
        // Draw black outline first
        annotationCtx.strokeText(displayText, x, y + 12);
        // Then draw white text on top
        annotationCtx.fillText(displayText, x, y + 12);
    }
}

function clearAnnotations() {
    if (confirm('Are you sure you want to clear all annotations for this image?')) {
        if (!currentImage) return;

        fetch('/api/annotations?filename=' + encodeURIComponent(currentImage))
            .then(response => {
                if (!response.ok) {
                    throw new Error('Network response was not ok');
                }
                return response.json();
            })
            .then(annotations => {
                console.log('Clear annotations response:', annotations, typeof annotations);
                if (annotations && Array.isArray(annotations) && annotations.length > 0) {
                    // Create an array of delete promises
                    const deletePromises = annotations.map(annotation => 
                        fetch('/api/annotations/delete', {
                            method: 'DELETE',
                            headers: { 'Content-Type': 'application/json' },
                            body: JSON.stringify({ id: annotation.id })
                        }).catch(error => {
                            console.error('Error deleting annotation:', error);
                            throw error;
                        })
                    );
                    
                    // Wait for all deletions to complete
                    return Promise.all(deletePromises);
                } else {
                    // No annotations to delete, return resolved promise
                    return Promise.resolve();
                }
            })
            .then(() => {
                // Only clear canvas and refresh after all deletions are complete
                if (annotationCtx) {
                    annotationCtx.clearRect(0, 0, annotationCanvas.width, annotationCanvas.height);
                }
                currentAnnotations = [];
                
                // Refresh annotated images list
                loadAnnotatedImages();
            })
            .catch(error => console.error('Error clearing annotations:', error));
    }
}

// Load annotated images
function loadAnnotatedImages() {
    fetch('/api/annotated-images')
        .then(response => response.json())
        .then(data => {
            const container = document.getElementById('annotated-images-list');
            if (data.annotated_images && data.annotated_images.length > 0) {
                container.innerHTML = data.annotated_images.map(filename => 
                    '<div class="bookmark-item" onclick="goToImage(\'' + filename + '\')">' +
                        '<div class="bookmark-filename">' + filename.replace('.png', '') + '</div>' +
                    '</div>'
                ).join('');
            } else {
                container.innerHTML = '<div class="empty-state">No annotated images yet</div>';
            }
        })
        .catch(error => {
            console.error('Error loading annotated images:', error);
            document.getElementById('annotated-images-list').innerHTML = 
                '<div class="empty-state">Error loading annotated images</div>';
        });
}

// Load bookmarked images
function loadBookmarks() {
    fetch('/api/bookmarks')
        .then(response => response.json())
        .then(data => {
            const container = document.getElementById('bookmarks-list');
            if (data.bookmarks && data.bookmarks.length > 0) {
                container.innerHTML = data.bookmarks.map(bookmark => 
                    '<div class="bookmark-item" onclick="goToImage(\'' + bookmark.filename + '\')">' +
                        '<div class="bookmark-filename">' + bookmark.filename.replace('.png', '') + '</div>' +
                        (bookmark.reason ? '<div class="bookmark-reason">' + escapeHtml(bookmark.reason) + '</div>' : '') +
                        '<div class="bookmark-date">' + new Date(bookmark.created_at).toLocaleDateString() + '</div>' +
                    '</div>'
                ).join('');
            } else {
                container.innerHTML = '<div class="empty-state">No bookmarked images yet</div>';
            }
        })
        .catch(error => {
            console.error('Error loading bookmarks:', error);
            document.getElementById('bookmarks-list').innerHTML = 
                '<div class="empty-state">Error loading bookmarks</div>';
        });
}

// Check bookmark status for current image
function checkBookmarkStatus() {
    if (!currentImage) return;
    
    const bookmarkDisplay = document.getElementById('bookmark-display');
    const bookmarkInputContainer = document.getElementById('bookmark-input-container');
    const reasonInput = document.getElementById('bookmark-reason');
    const saveButton = document.getElementById('bookmark-save');
    const mainContent = document.querySelector('.main-content');
    
    // Hide input and save button when checking status
    if (reasonInput) reasonInput.style.display = 'none';
    if (saveButton) saveButton.style.display = 'none';
    if (reasonInput) reasonInput.value = '';
    
    fetch('/api/bookmark/check?filename=' + encodeURIComponent(currentImage))
        .then(response => response.json())
        .then(data => {
            if (data.is_bookmarked) {
                // Show bookmark display with reason
                bookmarkDisplay.style.display = 'flex';
                bookmarkInputContainer.style.display = 'none';
                mainContent.classList.add('bookmarked');
                
                // Update the reason text
                const reasonText = document.getElementById('bookmark-reason-text');
                if (reasonText && data.reason) {
                    reasonText.textContent = data.reason;
                }
            } else {
                // Show input container
                bookmarkDisplay.style.display = 'none';
                bookmarkInputContainer.style.display = 'flex';
                mainContent.classList.remove('bookmarked');
            }
        })
        .catch(error => {
            console.error('Error checking bookmark status:', error);
        });
}

// Get current user info
function getCurrentUser() {
    fetch('/api/current-user')
        .then(response => {
            if (!response.ok) {
                throw new Error('Network response was not ok');
            }
            return response.json();
        })
        .then(data => {
            console.log('User data received:', data);
            const usernameSpan = document.getElementById('current-username');
            if (data.user && data.user.username) {
                usernameSpan.textContent = data.user.username;
            } else {
                usernameSpan.textContent = 'Unknown';
            }
        })
        .catch(error => {
            console.error('Error getting user info:', error);
            const usernameSpan = document.getElementById('current-username');
            if (usernameSpan) {
                usernameSpan.textContent = 'Error';
            }
        });
}

// Compression monitoring
let compressionStats = {
    totalRequests: 0,
    compressedRequests: 0,
    totalBytes: 0,
    compressedBytes: 0
};

// Monitor fetch requests for compression effectiveness
const originalFetch = window.fetch;
window.fetch = function(...args) {
    const startTime = performance.now();
    
    return originalFetch.apply(this, args).then(response => {
        const endTime = performance.now();
        const duration = endTime - startTime;
        
        // Track compression stats
        compressionStats.totalRequests++;
        const contentEncoding = response.headers.get('content-encoding');
        if (contentEncoding && contentEncoding.includes('gzip')) {
            compressionStats.compressedRequests++;
        }
        
        // Log performance for large resources
        const contentLength = response.headers.get('content-length');
        if (contentLength && parseInt(contentLength) > 10000) { // Log for files > 10KB
            console.log(`🚀 Loaded ${args[0]} in ${duration.toFixed(2)}ms, ${contentLength} bytes${contentEncoding ? ' (compressed)' : ''}`);
        }
        
        return response;
    });
};

// Function to get compression statistics
function getCompressionStats() {
    const compressionRatio = compressionStats.totalRequests > 0 
        ? (compressionStats.compressedRequests / compressionStats.totalRequests * 100).toFixed(1)
        : 0;
    
    console.log(`📊 Compression Stats: ${compressionStats.compressedRequests}/${compressionStats.totalRequests} requests compressed (${compressionRatio}%)`);
    return compressionStats;
}

// Initialize page
function initializePage() {
    console.log('initializePage called');
    
    // Log browser compression support
    console.log('🗜️ Browser supports gzip compression:', 'CompressionStream' in window);
    
    // Get current user info
    getCurrentUser();
    
    // Load annotated images and bookmarks
    loadAnnotatedImages();
    loadBookmarks();
    
    // Check bookmark status for current image
    checkBookmarkStatus();
    
    // Initialize navigation buttons state
    setTimeout(() => {
        updateNavigationButtons();
    }, 100); // Small delay to ensure DOM is ready
    
    // Initialize annotations with default tool (rectangle)
    setTimeout(() => {
        console.log('About to call initializeAnnotations');
        initializeAnnotations();
    }, 500); // Small delay to ensure image is loaded
    
    // Restore scroll position if provided in URL
    const urlParams = new URLSearchParams(window.location.search);
    const scrollPosition = urlParams.get('scroll');
    if (scrollPosition) {
        const sidebar = document.querySelector('.sidebar');
        if (sidebar) {
            sidebar.scrollTop = parseInt(scrollPosition);
        }
        // Clean up URL
        window.history.replaceState({}, document.title, window.location.pathname);
    }
    
    // Show compression stats every 10 seconds in development
    if (window.location.hostname === 'localhost') {
        setInterval(getCompressionStats, 10000);
    }
}

// Note: switchMode function is defined earlier in the file

// Keyboard navigation
document.addEventListener('keydown', function(e) {
    
    // Basic navigation (no modifiers)
    if (e.key === 'ArrowLeft' && !e.ctrlKey && !e.shiftKey && !e.altKey) {
        previousImage();
    } else if (e.key === 'ArrowRight' && !e.ctrlKey && !e.shiftKey && !e.altKey) {
        nextImage();
    }
    // Annotated navigation (with Ctrl key)
    else if (e.key === 'ArrowLeft' && e.ctrlKey && !e.shiftKey && !e.altKey) {
        e.preventDefault();
        previousAnnotatedImage();
    } else if (e.key === 'ArrowRight' && e.ctrlKey && !e.shiftKey && !e.altKey) {
        e.preventDefault();
        nextAnnotatedImage();
    }
    // Hundred images navigation (with Shift key)
    else if (e.key === 'ArrowLeft' && e.shiftKey && !e.ctrlKey && !e.altKey) {
        e.preventDefault();
        previousHundredImages();
    } else if (e.key === 'ArrowRight' && e.shiftKey && !e.ctrlKey && !e.altKey) {
        e.preventDefault();
        nextHundredImages();
    }
    // Beginning/End navigation (with Alt key)
    else if (e.key === 'ArrowLeft' && e.altKey && !e.ctrlKey && !e.shiftKey) {
        e.preventDefault();
        goToBeginning();
    } else if (e.key === 'ArrowRight' && e.altKey && !e.ctrlKey && !e.shiftKey) {
        e.preventDefault();
        goToEnd();
    }
    // Card navigation (with Ctrl+Shift key)
    else if (e.key === 'ArrowLeft' && e.ctrlKey && e.shiftKey && !e.altKey) {
        e.preventDefault();
        previousCard();
    } else if (e.key === 'ArrowRight' && e.ctrlKey && e.shiftKey && !e.altKey) {
        e.preventDefault();
        nextCard();
    }
});

// Help tooltip functions
function toggleHelpTooltip() {
    const tooltip = document.getElementById('help-tooltip');
    if (tooltip.style.display === 'none' || tooltip.style.display === '') {
        tooltip.style.display = 'block';
    } else {
        tooltip.style.display = 'none';
    }
}

// Close help tooltip when clicking outside
document.addEventListener('click', function(event) {
    const helpBtn = document.getElementById('help-btn');
    const tooltip = document.getElementById('help-tooltip');
    
    if (helpBtn && tooltip && !helpBtn.contains(event.target) && !tooltip.contains(event.target)) {
        tooltip.style.display = 'none';
    }
});

// Annotation interaction functions
function findAnnotationAt(x, y) {
    for (let annotation of currentAnnotations) {
        try {
            const coords = JSON.parse(annotation.coordinates);
            
            if (annotation.annotation_type === 'rectangle') {
                // Check if point is inside rectangle
                if (x >= coords.x && x <= coords.x + coords.width &&
                    y >= coords.y && y <= coords.y + coords.height) {
                    return annotation;
                }
            } else if (annotation.annotation_type === 'arrow') {
                // Check if point is near the arrow line (within 10 pixels)
                const distance = distanceToLine(x, y, coords.x1, coords.y1, coords.x2, coords.y2);
                if (distance <= 10) {
                    return annotation;
                }
            }
        } catch (e) {
            console.error('Error parsing annotation coordinates:', e);
        }
    }
    return null;
}

function distanceToLine(px, py, x1, y1, x2, y2) {
    // Calculate distance from point to line segment
    const A = px - x1;
    const B = py - y1;
    const C = x2 - x1;
    const D = y2 - y1;
    
    const dot = A * C + B * D;
    const lenSq = C * C + D * D;
    
    if (lenSq === 0) {
        // Line is actually a point
        return Math.sqrt(A * A + B * B);
    }
    
    let param = dot / lenSq;
    
    let xx, yy;
    if (param < 0) {
        xx = x1;
        yy = y1;
    } else if (param > 1) {
        xx = x2;
        yy = y2;
    } else {
        xx = x1 + param * C;
        yy = y1 + param * D;
    }
    
    const dx = px - xx;
    const dy = py - yy;
    return Math.sqrt(dx * dx + dy * dy);
}

function showAnnotationModal(annotation) {
    const modal = document.getElementById('annotation-modal');
    
    if (modal) {
        // Store current annotation ID and data for comments
        modal.dataset.annotationId = annotation.id;
        modal.dataset.annotationData = JSON.stringify(annotation);
        
        // Load comments for this annotation (will include description as first comment)
        loadComments(annotation.id);
        
        modal.style.display = 'block';
    }
}

function closeAnnotationModal() {
    const modal = document.getElementById('annotation-modal');
    if (modal) {
        modal.style.display = 'none';
        // Clear the comment textarea
        const commentTextarea = document.getElementById('new-comment');
        if (commentTextarea) {
            commentTextarea.value = '';
        }
    }
}

function loadComments(annotationId) {
    fetch(`/api/comments/${annotationId}/comments`)
        .then(response => {
            if (!response.ok) {
                throw new Error('Network response was not ok');
            }
            return response.json();
        })
        .then(comments => {
            displayComments(comments);
        })
        .catch(error => {
            console.error('Error loading comments:', error);
            displayComments([]);
        });
}

function displayComments(comments) {
    const commentsList = document.getElementById('comments-list');
    if (!commentsList) return;
    
    // Get annotation data to show description as first comment
    const modal = document.getElementById('annotation-modal');
    let allCommentsHtml = '';
    
    if (modal && modal.dataset.annotationData) {
        try {
            const annotation = JSON.parse(modal.dataset.annotationData);
            if (annotation.description && annotation.description.trim()) {
                // Add annotation description as the first comment
                allCommentsHtml += `
                    <div class="comment-item annotation-description">
                        <div class="comment-header">
                            <span class="comment-user">${annotation.username || 'Unknown'}</span>
                            <span class="comment-date">${new Date(annotation.created_at).toLocaleString()}</span>
                            <span class="annotation-type">${annotation.annotation_type.charAt(0).toUpperCase() + annotation.annotation_type.slice(1)}</span>
                        </div>
                        <div class="comment-text">${escapeHtml(annotation.description)}</div>
                    </div>
                `;
            }
        } catch (e) {
            console.error('Error parsing annotation data:', e);
        }
    }
    
    // Add regular comments
    if (comments.length === 0) {
        if (!allCommentsHtml) {
            commentsList.innerHTML = '<p style="color: #888; font-style: italic; text-align: center; margin: 20px 0;">No comments yet</p>';
            return;
        }
    } else {
        allCommentsHtml += comments.map(comment => {
            let imageHtml = '';
            if (comment.image_url) {
                imageHtml = `<img src="${comment.image_url}" alt="Comment image" class="comment-image" onclick="openImageModal('${comment.image_url}')">`;
            }
            
            return `
                <div class="comment-item">
                    <div class="comment-header">
                        <span class="comment-user">${comment.username || 'Unknown'}</span>
                        <span class="comment-date">${new Date(comment.created_at).toLocaleString()}</span>
                    </div>
                    <div class="comment-text">${escapeHtml(comment.comment)}</div>
                    ${imageHtml}
                </div>
            `;
        }).join('');
    }
    
    commentsList.innerHTML = allCommentsHtml;
}

function addComment() {
    const modal = document.getElementById('annotation-modal');
    const commentTextarea = document.getElementById('new-comment');
    const imageInput = document.getElementById('comment-image');
    
    if (!modal || !commentTextarea) return;
    
    const annotationId = modal.dataset.annotationId;
    const commentText = commentTextarea.value.trim();
    
    if (!annotationId || !commentText) {
        alert('Please enter a comment');
        return;
    }
    
    // Create FormData for multipart upload
    const formData = new FormData();
    formData.append('comment', commentText);
    
    // Add image if selected
    if (imageInput.files.length > 0) {
        formData.append('image', imageInput.files[0]);
    }
    
    fetch(`/api/comments/${annotationId}/comments`, {
        method: 'POST',
        body: formData
    })
    .then(response => {
        if (!response.ok) {
            throw new Error('Network response was not ok');
        }
        return response.json();
    })
    .then(() => {
        // Clear the form
        commentTextarea.value = '';
        imageInput.value = '';
        document.getElementById('selected-file-name').textContent = '';
        // Reload comments
        loadComments(annotationId);
    })
    .catch(error => {
        console.error('Error adding comment:', error);
        alert('Failed to add comment');
    });
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// File selection handling
document.addEventListener('DOMContentLoaded', function() {
    const imageInput = document.getElementById('comment-image');
    const fileNameSpan = document.getElementById('selected-file-name');
    
    if (imageInput && fileNameSpan) {
        imageInput.addEventListener('change', function(e) {
            if (e.target.files.length > 0) {
                const file = e.target.files[0];
                fileNameSpan.textContent = `Selected: ${file.name}`;
            } else {
                fileNameSpan.textContent = '';
            }
        });
    }
    
    // Handle Enter key in bookmark reason input
    const bookmarkReasonInput = document.getElementById('bookmark-reason');
    if (bookmarkReasonInput) {
        bookmarkReasonInput.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                saveBookmark();
            }
        });
    }
});

// Image modal for viewing full-size images
function openImageModal(imageUrl) {
    const modal = document.createElement('div');
    modal.className = 'modal';
    modal.style.display = 'block';
    modal.innerHTML = `
        <div class="modal-content" style="max-width: 90vw; max-height: 90vh; padding: 0;">
            <span class="close" onclick="this.parentElement.parentElement.remove()" style="position: absolute; top: 10px; right: 20px; z-index: 1001;">&times;</span>
            <img src="${imageUrl}" style="width: 100%; height: 100%; object-fit: contain;">
        </div>
    `;
    
    // Close modal when clicking outside
    modal.addEventListener('click', function(e) {
        if (e.target === modal) {
            modal.remove();
        }
    });
    
    document.body.appendChild(modal);
}




// Function to open image in borderless window sized to the image
function openBorderlessWindow(imageUrl) {
    // Create a temporary image to get the natural dimensions
    const tempImg = new Image();
    tempImg.onload = function() {
        const imageWidth = this.naturalWidth;
        const imageHeight = this.naturalHeight;
        
        // Calculate window size with some padding
        const padding = 40;
        const windowWidth = Math.min(imageWidth + padding, screen.width - 100);
        const windowHeight = Math.min(imageHeight + padding, screen.height - 100);
        
        // Center the window on screen
        const left = (screen.width - windowWidth) / 2;
        const top = (screen.height - windowHeight) / 2;
        
        // Open borderless window
        const newWindow = window.open('', '_blank', 
            `width=${windowWidth},height=${windowHeight},left=${left},top=${top},` +
            'menubar=no,toolbar=no,location=no,status=no,scrollbars=no,resizable=yes,addressbar=no'
        );
        
        if (newWindow) {
            newWindow.document.write(`
                <!DOCTYPE html>
                <html>
                <head>
                    <title>Image</title>
                    <style>
                        body { 
                            margin: 0; 
                            padding: 0; 
                            background: #1a1a1a; 
                            display: flex; 
                            justify-content: center; 
                            align-items: center; 
                            min-height: 100vh;
                            overflow: hidden;
                        }
                        img { 
                            max-width: 100%; 
                            max-height: 100%; 
                            object-fit: contain;
                            border: none;
                        }
                    </style>
                </head>
                <body>
                    <img src="${imageUrl}" alt="Original Image">
                </body>
                </html>
            `);
            newWindow.document.close();
        }
    };
    tempImg.src = imageUrl;
}

