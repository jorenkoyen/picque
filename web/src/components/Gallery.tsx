import {useEffect, useState} from "react";
import {GalleryItem, type Photo} from "./GalleryItem";

export function Gallery() {
  const [photos, setPhotos] = useState<Photo[]>([]);

  useEffect(() => {
    fetch("/api/images")
      .then(res => res.json())
      .then(data => {
        const images = data as Photo[];
        images.sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime());
        setPhotos(images);
      });
  }, []);

  return (
    <div className="gallery-grid">
      {photos.map(p => (
        <GalleryItem key={p.filename} photo={p}/>
      ))}
    </div>
  );
}
