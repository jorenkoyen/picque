import {useState} from "react";

export interface Photo {
  filename: string;
  guestName?: string; // optional
  timestamp: string;
}

interface GalleryItemProps {
  photo: Photo;
}

export function GalleryItem({ photo }: GalleryItemProps) {
  const [isModalOpen, setModalOpen] = useState(false);

  const handleOpen = () => setModalOpen(true);
  const handleClose = () => setModalOpen(false);

  return (
    <>
      {/* Thumbnail */}
      <img
        src={`/api/images/${photo.filename}`}
        alt={photo.filename}
        loading="lazy"
        className="gallery-thumb"
        onClick={handleOpen}
      />

      {/* Modal */}
      {isModalOpen && (
        <div className="modal-overlay" onClick={handleClose}>
          <img
            src={`/api/images/${photo.filename}`}
            alt={photo.filename}
            className="modal-image"
            onClick={(e) => e.stopPropagation()} // prevent modal close on image click
          />
          <button className="modal-close" onClick={handleClose}>
            &times;
          </button>
        </div>
      )}
    </>
  );
}