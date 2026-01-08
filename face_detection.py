import logging
import sys
import cv2

def detect_humans(video_path, output_file):
    logging.basicConfig(level=logging.DEBUG, format='%(asctime)s - %(levelname)s - %(message)s')
    logging.info("Starting video processing...")

    # Initialize video capture
    video_capture = cv2.VideoCapture(video_path)
    if not video_capture.isOpened():
        logging.error(f"Error: Unable to open video file {video_path}")
        return

    logging.info("Video file opened successfully.")

    # Initialize HOG descriptor/person detector
    hog = cv2.HOGDescriptor()
    hog.setSVMDetector(cv2.HOGDescriptor_getDefaultPeopleDetector())

    # Track processed frames and detections
    processed_frames = set()
    frame_detections = {}

    with open(output_file, 'w') as f:
        frame_number = 0

        while True:
            ret, frame = video_capture.read()
            if not ret:
                logging.info("End of video or error reading frame.")
                break

            # Only process every 100th frame
            if frame_number % 100 == 0:
                logging.debug(f"Processing frame {frame_number}")
                gray_frame = cv2.cvtColor(frame, cv2.COLOR_BGR2GRAY)
               
                # Detect humans in the frame using HOG
                boxes, weights = hog.detectMultiScale(gray_frame, winStride=(8, 8), padding=(4, 4), scale=1.03)

                # Find the largest face in the frame
                largest_detection = None
                max_area = 0

                for (x, y, w, h) in boxes:
                    area = w * h
                    if area > max_area:
                        max_area = area
                        largest_detection = (x, y, w, h)

                # Store largest detection in frame_detections if not already processed
                if frame_number not in processed_frames and largest_detection is not None:
                    x, y, w, h = largest_detection
                    frame_detections[frame_number] = x
                    processed_frames.add(frame_number)

            frame_number += 1

        # Write detections to file
        for frame_num, x in frame_detections.items():
            f.write(f"Frame {frame_num}: (x: {x})\n")

    # Release the video capture object
    video_capture.release()
    logging.info("Video processing complete. Results written to file.")

if __name__ == "__main__":
    if len(sys.argv) != 3:
        logging.error("Usage: python detect_humans.py <input_video_path> <output_file_path>")
        sys.exit(1)

    video_path = sys.argv[1]
    output_file = sys.argv[2]

    logging.info(f"Input video path: {video_path}")
    logging.info(f"Output file path: {output_file}")

    detect_humans(video_path, output_file)
