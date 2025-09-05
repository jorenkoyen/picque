interface ProgressBarProps {
  progress: number;
}

export function ProgressBar({progress}: ProgressBarProps) {
  return (
    <div className="progress-bar-container">
      <div
        className="progress-bar"
        style={{width: `${progress}%`, transition: "width 0.3s"}}
      />
    </div>
  );
}
