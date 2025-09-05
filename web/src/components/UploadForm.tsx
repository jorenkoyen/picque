import {type ChangeEvent, useRef, useState} from "react";
import {FileProgress, type ProgressStatus} from "./FileProgress.tsx";
import {uploadFile} from "../api/upload.ts";
import { useNavigate } from "react-router-dom";


export function UploadForm() {
  const [isSelection, setIsSelection] = useState<boolean>(true);
  const [isDone, setIsDone] = useState(false);
  const [files, setFiles] = useState<Record<string, File>>({});
  const [progress, setProgress] = useState<Record<string, number>>({});
  const fileInputRef = useRef<HTMLInputElement>(null);
  const navigate = useNavigate();

  function generateId() {
    const array = new Uint8Array(16);
    crypto.getRandomValues(array);
    return Array.from(array, b => b.toString(16).padStart(2, '0')).join('');
  }

  function navigateToGallery() {
    navigate("/gallery");
  }

  const handleFilesSelected = async (e: ChangeEvent<HTMLInputElement>) => {
    const _files = Array.from(e.target.files || []);

    // create a map of records with filenames
    const collection: Record<string, File> = {};
    for (let file of _files) {
      const id = generateId();
      collection[id] = file;
    }
    setFiles(collection);

    // selection has occurred show overview
    setIsSelection(false);

    // upload files to server (one-by-one)
    for (const [id, file] of Object.entries(collection)) {
      try {
        await uploadFile(file, (p) => {
          setProgress(prev => ({...prev, [id]: p}));
        })
      } catch (e) {
        console.error(e);
        setProgress(prev => ({...prev, [id]: -1}));
      }
    }

    // mark upload as done
    setIsDone(true);
  }

  const handleFileUploadClicked = () => {
    fileInputRef.current?.click();
  }


  if (isSelection) {
    return (
      <div className="file-input-container" onClick={handleFileUploadClicked}>
        <input ref={fileInputRef} type="file" multiple accept="image/*" onChange={handleFilesSelected} style={{display: 'none'}} />
        <div>
          <div className="file-input__text">
            <span className="highlight">Click to upload</span>
            <span className="helper">PNG, JPEG (max 20MB)</span>
          </div>
        </div>
      </div>
    )
  }
  else {
    return (
      <div className="progress-list">
        {isDone && (
          <>
            <div className="progress__continue" onClick={navigateToGallery}>
              View Gallery <span className="arrow">→</span>
            </div>
          </>
        )}

        {Object.entries(files).map(([key, file]) => {
          let progressPercentage = progress[key] || 0;
          let status: ProgressStatus = 'in_progress';
          if (progressPercentage >= 100) {
            status = 'completed';
          }
          else if (progressPercentage < 0) {
            status = 'error';
            progressPercentage = 0; // reset to 0 for visualization
          }

          return <FileProgress progress={progressPercentage} filename={file.name} status={status} />
        })}
      </div>
    )
  }
}
