"use client";

import { useEffect, useRef, useState } from "react";

import { Button } from "@/src/components/button";
import { Notice } from "@/src/components/notice";

type Detector = { detect: (source: CanvasImageSource) => Promise<{ rawValue: string }[]> };
type DetectorConstructor = new (options: { formats: string[] }) => Detector;

const INTERVAL = 200;
const WIDTH = 640;

async function createReader(): Promise<(canvas: HTMLCanvasElement, context: CanvasRenderingContext2D) => Promise<string | null>> {
  const native = (window as unknown as { BarcodeDetector?: DetectorConstructor & { getSupportedFormats?: () => Promise<string[]> } }).BarcodeDetector;
  if (native && (await native.getSupportedFormats?.())?.includes("qr_code")) {
    const detector = new native({ formats: ["qr_code"] });
    return async (canvas) => (await detector.detect(canvas))[0]?.rawValue ?? null;
  }
  const { default: jsQR } = await import("jsqr");
  return (canvas, context) => {
    const { data } = context.getImageData(0, 0, canvas.width, canvas.height);
    return Promise.resolve(jsQR(data, canvas.width, canvas.height, { inversionAttempts: "dontInvert" })?.data ?? null);
  };
}

function cameraProblem(cause: unknown) {
  if (cause instanceof DOMException && cause.name === "NotAllowedError") return "Izin kamera ditolak. Izinkan kamera lewat pengaturan situs, atau minta bantuan petugas.";
  if (cause instanceof DOMException && cause.name === "NotFoundError") return "Kamera tidak ditemukan di perangkat ini. Minta bantuan petugas untuk check-in.";
  return "Kamera tidak dapat dibuka. Tutup aplikasi lain yang memakai kamera, lalu coba lagi.";
}

/** Reads QR codes from the camera. Frames stay on the device and are never uploaded. */
export function Scanner({ onScan, paused }: Readonly<{ onScan: (value: string) => void; paused: boolean }>) {
  const video = useRef<HTMLVideoElement>(null);
  const [active, setActive] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const latest = useRef({ onScan, paused });
  useEffect(() => {
    latest.current = { onScan, paused };
  });

  useEffect(() => {
    if (!active) return;
    let stopped = false;
    let stream: MediaStream | null = null;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const canvas = document.createElement("canvas");
    const context = canvas.getContext("2d", { willReadFrequently: true });

    async function start() {
      try {
        stream = await navigator.mediaDevices.getUserMedia({ audio: false, video: { facingMode: { ideal: "environment" } } });
        const element = video.current;
        if (stopped || !element || !context) {
          stream.getTracks().forEach((track) => track.stop());
          return;
        }
        element.srcObject = stream;
        await element.play();
        const read = await createReader();
        const tick = async () => {
          if (stopped) return;
          if (!latest.current.paused && element.videoWidth > 0) {
            canvas.width = WIDTH;
            canvas.height = Math.round((element.videoHeight / element.videoWidth) * WIDTH);
            context.drawImage(element, 0, 0, canvas.width, canvas.height);
            const value = await read(canvas, context).catch(() => null);
            if (value) latest.current.onScan(value);
          }
          timer = setTimeout(() => void tick(), INTERVAL);
        };
        void tick();
      } catch (cause) {
        if (stopped) return;
        setProblem(cameraProblem(cause));
        setActive(false);
      }
    }
    void start();
    return () => {
      stopped = true;
      clearTimeout(timer);
      stream?.getTracks().forEach((track) => track.stop());
    };
  }, [active]);

  return (
    <div className="grid gap-4">
      {problem && (
        <Notice live tone="error">
          <p className="font-bold">{problem}</p>
        </Notice>
      )}
      {active ? (
        <>
          <video aria-label="Tampilan kamera" className="aspect-square w-full max-w-md rounded-sheet bg-ink object-cover" muted playsInline ref={video} />
          <Button className="justify-self-start" look="secondary" onClick={() => setActive(false)}>
            Tutup kamera
          </Button>
        </>
      ) : (
        <Button
          className="w-full sm:w-fit"
          icon="camera"
          onClick={() => {
            setProblem(null);
            if (typeof navigator.mediaDevices?.getUserMedia === "function") setActive(true);
            else setProblem("Browser ini tidak dapat membuka kamera. Pindai QR dengan aplikasi kamera ponsel, atau minta bantuan petugas.");
          }}
          size="large"
        >
          Buka kamera
        </Button>
      )}
    </div>
  );
}
