'use client';

import { useRef, type PointerEvent } from 'react';
import { DrawingShape } from './drawing-shape';
import { indexOfTime, type Drawing, type DrawingPoint } from './drawings';
import type { useDrawingTool, DrawingView } from './use-drawing-tool';

/** Only the primary pointer, and for a mouse the left button. */
const isMain = (e: PointerEvent) => e.isPrimary !== false && !(e.pointerType === 'mouse' && e.button !== 0);

/**
 * Drawings inside the chart's svg, clipped to the price pane. With a tool chosen a transparent cover takes the
 * pointer; without one the shapes can be selected and dragged. Events it handles never reach the chart.
 */
export function DrawingLayer({
  view,
  tools,
  drawings,
  clipPath,
  formatPrice,
}: {
  view: DrawingView;
  tools: ReturnType<typeof useDrawingTool>;
  drawings: Drawing[];
  clipPath: string;
  formatPrice: (price: number) => string;
}) {
  const pressed = useRef<number | null>(null);
  const { tool, draft, drag, marker, selectedId } = tools;
  const { left, top, width, height } = view;

  const toScreen = (p: DrawingPoint) => ({
    x: view.x(indexOfTime(view.times, p.time) - view.start),
    y: view.y(p.price),
  });
  /** The bar and price under the pointer, kept inside the pane. */
  const pointAt = (e: PointerEvent<SVGElement>): DrawingPoint => {
    const rect = e.currentTarget.ownerSVGElement!.getBoundingClientRect();
    const i = Math.floor((e.clientX - rect.left - left) / view.slot);
    return {
      time: view.times[view.start + Math.min(view.candles.length - 1, Math.max(0, i))],
      price: view.priceAt(Math.min(top + height, Math.max(top, e.clientY - rect.top))),
    };
  };
  const priceLabel = (y: number) => formatPrice(view.priceAt(y));
  const shape = { left, right: left + width, priceLabel };
  const at = marker && toScreen(marker);

  return (
    <g clipPath={clipPath}>
      {drawings.map((saved) => {
        const d = drag?.to.id === saved.id ? drag.to : saved;
        const mine = (e: PointerEvent) => drag?.from.id === d.id && drag.pointerId === e.pointerId;
        return (
          <g
            key={d.id}
            data-drawing={d.id}
            className="cursor-move touch-none"
            onPointerDown={(e) => {
              if (!isMain(e)) return;
              e.stopPropagation();
              e.currentTarget.setPointerCapture?.(e.pointerId);
              const handle = (e.target as Element).getAttribute('data-handle');
              tools.dragStart(d, handle === null ? null : Number(handle), pointAt(e), e.pointerId, e.clientX, e.clientY);
            }}
            onPointerMove={(e) => {
              if (!mine(e)) return;
              e.stopPropagation();
              tools.dragTo(pointAt(e), e.clientX, e.clientY);
            }}
            onPointerUp={(e) => {
              if (!mine(e)) return;
              e.stopPropagation();
              tools.dragEnd(pointAt(e), e.clientX, e.clientY);
            }}
            onPointerCancel={(e) => {
              e.stopPropagation();
              tools.dragCancel();
            }}
            onDoubleClick={(e) => e.stopPropagation()}
          >
            <DrawingShape kind={d.kind} points={d.points.map(toScreen)} selected={selectedId === d.id} {...shape} />
          </g>
        );
      })}
      {tool && draft && <DrawingShape kind={tool} points={draft.map(toScreen)} selected {...shape} />}
      {tool && at && (
        <g data-marker pointerEvents="none">
          <line x1={left} x2={left + width} y1={at.y} y2={at.y} stroke="var(--color-text)" strokeDasharray="3 3" />
          <line x1={at.x} x2={at.x} y1={top} y2={top + height} stroke="var(--color-text)" strokeDasharray="3 3" />
          <circle cx={at.x} cy={at.y} r={5} fill="none" stroke="var(--color-text)" strokeWidth={2} />
          <text x={left + 6} y={at.y - 5} className="num fill-text text-[11px]">
            {formatPrice(marker.price)}
          </text>
        </g>
      )}
      {tool && (
        <rect
          data-drawing="cover"
          x={left}
          y={top}
          width={width}
          height={height}
          fill="transparent"
          className="cursor-crosshair touch-none"
          onPointerDown={(e) => {
            e.stopPropagation();
            if (!isMain(e)) return;
            e.currentTarget.setPointerCapture?.(e.pointerId);
            pressed.current = e.pointerId;
            tools.press(pointAt(e));
          }}
          onPointerMove={(e) => {
            e.stopPropagation();
            if (e.isPrimary !== false) tools.move(pointAt(e));
          }}
          onPointerUp={(e) => {
            e.stopPropagation();
            if (pressed.current !== e.pointerId) return;
            pressed.current = null;
            tools.release(pointAt(e));
          }}
          onPointerCancel={(e) => {
            e.stopPropagation();
            pressed.current = null;
            tools.cancel();
          }}
          onDoubleClick={(e) => e.stopPropagation()}
        />
      )}
    </g>
  );
}
