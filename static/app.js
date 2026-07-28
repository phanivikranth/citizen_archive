(function () {
  const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  /* Banner swatches */
  const swatchbox = document.getElementById('swatchbox');
  swatchbox?.querySelectorAll('button').forEach((btn) => {
    btn.addEventListener('click', () => {
      document.documentElement.setAttribute('data-banner', btn.dataset.c);
      swatchbox.querySelectorAll('button').forEach((b) => b.classList.remove('active'));
      btn.classList.add('active');
      localStorage.setItem('ca-banner', btn.dataset.c);
    });
  });
  const savedBanner = localStorage.getItem('ca-banner');
  if (savedBanner) {
    document.documentElement.setAttribute('data-banner', savedBanner);
    swatchbox?.querySelector(`button[data-c="${savedBanner}"]`)?.classList.add('active');
  }

  /* Auth popover */
  const authPopover = document.getElementById('authPopover');
  const popoverTitle = document.getElementById('popoverTitle');
  document.getElementById('loginBtn')?.addEventListener('click', (e) => {
    if (popoverTitle) popoverTitle.textContent = 'Log in with';
    authPopover?.removeAttribute('hidden');
    e.stopPropagation();
  });
  document.getElementById('signupBtn')?.addEventListener('click', (e) => {
    if (popoverTitle) popoverTitle.textContent = 'Sign up with';
    authPopover?.removeAttribute('hidden');
    e.stopPropagation();
  });
  document.addEventListener('click', (e) => {
    if (!authPopover || authPopover.hasAttribute('hidden')) return;
    if (!authPopover.contains(e.target) && !e.target.closest('#loginBtn') && !e.target.closest('#signupBtn')) {
      authPopover.setAttribute('hidden', '');
    }
  });

  /* Lightbox */
  const lightbox = document.getElementById('lightbox');
  const lightboxContent = document.getElementById('lightbox-content');

  function openLightbox(html) {
    if (!lightbox || !lightboxContent) return;
    lightboxContent.innerHTML = html;
    lightbox.removeAttribute('hidden');
  }

  function closeLightbox() {
    lightbox?.setAttribute('hidden', '');
    if (lightboxContent) lightboxContent.innerHTML = '';
  }

  lightbox?.addEventListener('click', (e) => {
    if (e.target === lightbox) closeLightbox();
  });

  document.body.addEventListener('click', (e) => {
    if (e.target.closest('[data-close-lightbox]')) {
      closeLightbox();
      return;
    }
    const card = e.target.closest('[data-lightbox]');
    if (!card) return;
    const kind = card.getAttribute('data-lightbox');
    const id = card.getAttribute('data-id');
    const url = kind === 'photo' ? `/fragments/photo?id=${id}` : `/fragments/video?id=${id}`;
    fetch(url, { headers: { 'HX-Request': 'true' } })
      .then((r) => r.text())
      .then(openLightbox);
  });

  /* Upload modal */
  const uploadModal = document.getElementById('upload-modal');
  const uploadOpen = document.getElementById('upload-open');
  const dropzone = document.getElementById('dropzone');
  const dzLabel = document.getElementById('dzLabel');
  const fileInput = document.getElementById('upload-file');
  const uploadForm = document.getElementById('upload-form');
  const uploadSubmit = document.getElementById('upload-submit');
  const upTitle = document.getElementById('upTitle');
  const upLocation = document.getElementById('upLocation');
  const upDate = document.getElementById('upDate');
  const upDesc = document.getElementById('upDesc');

  function closeUpload() {
    uploadModal?.setAttribute('hidden', '');
    resetUploadForm();
  }

  function resetUploadForm() {
    if (fileInput) fileInput.value = '';
    if (upTitle) upTitle.value = '';
    if (upLocation) upLocation.value = '';
    if (upDate) upDate.value = '';
    if (upDesc) upDesc.value = '';
    dropzone?.classList.remove('has-file');
    if (dzLabel) {
      dzLabel.style.display = '';
      dzLabel.innerHTML = '<strong>Choose a file</strong> or drag it here — photo or video';
    }
    dropzone?.querySelector('.dz-preview')?.remove();
    updateSubmitState();
  }

  function updateSubmitState() {
    if (!uploadSubmit) return;
    const hasFile = fileInput?.files?.[0];
    uploadSubmit.disabled = !(hasFile && upTitle?.value.trim() && upLocation?.value.trim() && upDate?.value);
  }

  uploadOpen?.addEventListener('click', () => uploadModal?.removeAttribute('hidden'));
  document.getElementById('upload-cancel')?.addEventListener('click', closeUpload);
  document.getElementById('upload-cancel-secondary')?.addEventListener('click', closeUpload);
  uploadModal?.addEventListener('click', (e) => {
    if (e.target === uploadModal) closeUpload();
  });

  fileInput?.addEventListener('change', () => {
    const file = fileInput.files?.[0];
    if (!file || !dropzone) return;
    dropzone.classList.add('has-file');
    dropzone.querySelector('.dz-preview')?.remove();
    if (dzLabel) dzLabel.style.display = 'none';
    let preview;
    if (file.type.startsWith('video/')) {
      preview = document.createElement('video');
      preview.src = URL.createObjectURL(file);
      preview.controls = true;
      preview.muted = true;
    } else {
      preview = document.createElement('img');
      preview.src = URL.createObjectURL(file);
    }
    preview.className = 'dz-preview';
    dropzone.appendChild(preview);
    if (!upTitle.value.trim()) {
      upTitle.value = file.name.replace(/\.[^.]+$/, '').replace(/[_-]+/g, ' ');
    }
    updateSubmitState();
  });

  [upTitle, upLocation, upDate].forEach((el) => el?.addEventListener('input', updateSubmitState));

  uploadForm?.addEventListener('submit', async (e) => {
    e.preventDefault();
    const file = fileInput?.files?.[0];
    if (!file || uploadSubmit?.disabled) return;
    const fd = new FormData(uploadForm);
    fd.set('file', file);
    if (file.type.startsWith('video/')) {
      const meta = {
        title: fd.get('title'),
        location: fd.get('location'),
        taken_on: fd.get('taken_on'),
        description: fd.get('description') || '',
      };
      const urlRes = await fetch('/upload/video/url', { method: 'POST' });
      if (!urlRes.ok) return alert('Could not start video upload');
      const { uploadURL, uid } = await urlRes.json();
      const up = new FormData();
      up.append('file', file);
      const streamRes = await fetch(uploadURL, { method: 'POST', body: up });
      if (!streamRes.ok) return alert('Stream upload failed');
      const complete = await fetch('/upload/video/complete', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ...meta, stream_uid: uid }),
      });
      if (!complete.ok) return alert('Could not save video');
      closeUpload();
      showToast('Video submitted for processing');
      return;
    }
    const res = await fetch('/upload/photo', { method: 'POST', body: fd });
    if (!res.ok) return alert('Upload failed');
    const html = await res.text();
    const rail = document.getElementById('photo-rail');
    if (rail) rail.insertAdjacentHTML('afterbegin', html);
    closeUpload();
    showToast('Published to the archive');
  });

  /* Search results panel visibility + pagination size sync */
  document.body.addEventListener('htmx:afterSwap', (evt) => {
    if (evt.detail.target?.id === 'resultsWrap') {
      evt.detail.target.classList.add('active');
      bindPaginationSize(evt.detail.target);
    }
    if (evt.detail.target?.id === 'video-rail') {
      initVideoSequence();
    }
  });

  function bindPaginationSize(root) {
    const select = root.querySelector('.results-toolbar select');
    const hidden = root.querySelector('#pagination-size');
    if (!select || !hidden) return;
    select.addEventListener('change', () => {
      hidden.value = select.value;
    });
  }

  bindPaginationSize(document.getElementById('resultsWrap'));

  /* Video hover sequence (Stream thumbnail GIF, ~12s per card) */
  function initVideoSequence() {
    const track = document.querySelector('[data-video-sequence]');
    if (!track || reducedMotion) return;
    const cards = [...track.querySelectorAll('.video-card')];
    cards.forEach((c, i) => {
      c.dataset.index = String(i);
    });
    let sequenceActive = false;
    let sequenceTimer = null;

    function stopSequence() {
      sequenceActive = false;
      clearTimeout(sequenceTimer);
      cards.forEach((c) => {
        c.classList.remove('is-sequencing');
        const img = c.querySelector('.video-thumb');
        const poster = c.getAttribute('data-poster');
        if (img && poster) img.src = poster;
      });
    }

    function playCardAt(startIndex) {
      if (!sequenceActive || startIndex >= cards.length) {
        stopSequence();
        return;
      }
      const card = cards[startIndex];
      const gif = card.getAttribute('data-gif');
      const poster = card.getAttribute('data-poster');
      const img = card.querySelector('.video-thumb');
      if (img && gif) img.src = gif;
      sequenceTimer = window.setTimeout(() => {
        if (img && poster) img.src = poster;
        playCardAt(startIndex + 1);
      }, 12000);
    }

    track.onmouseenter = null;
    track.onmouseleave = null;
    track.addEventListener('mouseenter', (e) => {
      const card = e.target.closest('.video-card');
      if (!card || sequenceActive) return;
      sequenceActive = true;
      playCardAt(parseInt(card.dataset.index || '0', 10));
    }, true);
    track.addEventListener('mouseleave', stopSequence);
  }

  initVideoSequence();

  function showToast(message) {
    const toast = document.getElementById('toast');
    if (!toast) return;
    toast.textContent = message;
    toast.classList.add('show');
    window.setTimeout(() => toast.classList.remove('show'), 2200);
  }
})();
