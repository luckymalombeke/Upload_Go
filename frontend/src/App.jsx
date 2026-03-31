import React, { useState, useRef } from 'react';

function App() {
  const [file, setFile] = useState(null);
  const [status, setStatus] = useState({ type: '', message: '' });
  const [isHovering, setIsHovering] = useState(false);
  const fileInputRef = useRef(null);

  const handleFileChange = (e) => {
    if (e.target.files && e.target.files[0]) {
      setFile(e.target.files[0]);
      setStatus({ type: '', message: '' });
    }
  };

  const handleDragOver = (e) => {
    e.preventDefault();
    setIsHovering(true);
  };

  const handleDragLeave = () => {
    setIsHovering(false);
  };

  const handleDrop = (e) => {
    e.preventDefault();
    setIsHovering(false);
    if (e.dataTransfer.files && e.dataTransfer.files[0]) {
      setFile(e.dataTransfer.files[0]);
      setStatus({ type: '', message: '' });
    }
  };

  const handleUpload = async () => {
    if (!file) return;

    setStatus({ type: 'loading', message: '🚀 Mengunggah file...' });

    const formData = new FormData();
    formData.append('file', file);

    try {
      const response = await fetch('http://localhost:8081/upload', {
        method: 'POST',
        body: formData,
      });

      if (response.ok) {
        const text = await response.text();
        setStatus({ type: 'success', message: text });
        setFile(null); // Reset setelah berhasil
      } else {
        const errText = await response.text();
        setStatus({ type: 'error', message: errText || 'Gagal mengunggah.' });
      }
    } catch (error) {
      console.error(error);
      setStatus({ type: 'error', message: 'Gagal menghubungi server Go. Pastikan server berjalan di port 8081!' });
    }
  };

  return (
    <div className="app-container">
      <div className="upload-card">
        <div className="header">
          <h1>Go <span style={{color: '#a855f7'}}>X</span> React</h1>
          <p>Unggah file secara cerdas menggunakan React dan Go</p>
        </div>

        {!file ? (
          <div 
            className={`drop-zone ${isHovering ? 'active' : ''}`}
            onDragOver={handleDragOver}
            onDragLeave={handleDragLeave}
            onDrop={handleDrop}
            onClick={() => fileInputRef.current?.click()}
          >
            <div className="upload-icon">🚀</div>
            <p>Klik atau Seret file Anda ke sini</p>
            <span>Mendukung semua format file (.pdf, .png, .mp4, dsb)</span>
            <input 
              type="file" 
              ref={fileInputRef} 
              onChange={handleFileChange} 
              className="file-input"
            />
          </div>
        ) : (
          <div className="file-info">
            <div className="file-name">📎 {file.name}</div>
            <button 
              className="remove-btn" 
              onClick={() => { setFile(null); setStatus({ type: '', message: '' }); }}
              title="Ganti File"
            >
              ✕
            </button>
          </div>
        )}

        <button 
          className="upload-btn" 
          onClick={handleUpload}
          disabled={!file || status.type === 'loading'}
        >
          {status.type === 'loading' ? 'Mengunggah...' : 'Kirim File ke Go'}
        </button>

        {status.message && (
          <div className={`status-message ${status.type}`}>
            {status.message}
          </div>
        )}
      </div>
    </div>
  );
}

export default App;
