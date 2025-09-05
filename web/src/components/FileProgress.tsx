export type ProgressStatus = 'completed' | 'error' | 'in_progress';

interface FileProgressProps {
  progress: number;
  filename: string;
  status: ProgressStatus;
}

export function FileProgress({progress, filename, status}: FileProgressProps) {

  return (
    <div className={`file-progress ${status}`}>

      <div className="file-progress__info">
        <span className="name">{filename}</span>
      </div>

      <div className="file-progress__bar_container">
        <div
          className={`file-progress__bar ${status}`}
          style={{width: `${progress}%`, height: "100%", transition: "width 0.3s"}}
        />
      </div>
    </div>
  )

}