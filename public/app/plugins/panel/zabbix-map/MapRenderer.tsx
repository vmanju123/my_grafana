import React, { useMemo, useRef, useState } from 'react';
import { MapModel, MapNode, ZabbixMapPanelOptions } from './types';

interface Props {
  map: MapModel;
  width: number;
  height: number;
  options: ZabbixMapPanelOptions;
}

interface TooltipState {
  node: MapNode;
  x: number;
  y: number;
}

export const MapRenderer: React.FC<Props> = ({ map, width, height, options }) => {
  const svgRef = useRef<SVGSVGElement | null>(null);
  const [scale, setScale] = useState(1);
  const [pan, setPan] = useState({ x: 0, y: 0 });
  const [dragging, setDragging] = useState(false);
  const dragRef = useRef({ startX: 0, startY: 0, panX: 0, panY: 0 });
  const [tooltip, setTooltip] = useState<TooltipState | null>(null);

  const nodeById = useMemo(() => {
    const out: Record<string, MapNode> = {};
    for (const n of map.nodes) {
      out[n.id] = n;
    }
    return out;
  }, [map.nodes]);

  const onMouseDown = (evt: React.MouseEvent<SVGSVGElement>) => {
    if (!options.enableZoom) {
      return;
    }

    const target = evt.target as Element;
    if (target && target.closest && target.closest('[data-node-group="true"]')) {
      return;
    }

    setDragging(true);
    dragRef.current = {
      startX: evt.clientX,
      startY: evt.clientY,
      panX: pan.x,
      panY: pan.y,
    };
  };

  const onMouseMove = (evt: React.MouseEvent<HTMLDivElement>) => {
    if (!dragging) {
      return;
    }

    const dx = evt.clientX - dragRef.current.startX;
    const dy = evt.clientY - dragRef.current.startY;

    setPan({
      x: dragRef.current.panX + dx,
      y: dragRef.current.panY + dy,
    });
  };

  const onMouseUp = () => {
    setDragging(false);
  };

  const onWheel = (evt: React.WheelEvent<SVGSVGElement>) => {
    if (!options.enableZoom || !svgRef.current) {
      return;
    }

    evt.preventDefault();

    const rect = svgRef.current.getBoundingClientRect();
    const mouseX = evt.clientX - rect.left;
    const mouseY = evt.clientY - rect.top;
    const factor = evt.deltaY > 0 ? 0.9 : 1.1;
    const nextScale = clamp(scale * factor, 0.4, 4);
    const ratio = nextScale / scale;

    setPan(prev => ({
      x: mouseX - (mouseX - prev.x) * ratio,
      y: mouseY - (mouseY - prev.y) * ratio,
    }));

    setScale(nextScale);
  };

  const bgImage = map.backgroundImage || options.backgroundImageUrl;

  return (
    <div
      style={{
        position: 'relative',
        width: `${width}px`,
        height: `${height}px`,
        overflow: 'hidden',
        background: '#141a21',
        cursor: dragging ? 'grabbing' : 'default',
      }}
      onMouseMove={onMouseMove}
      onMouseUp={onMouseUp}
      onMouseLeave={() => {
        setDragging(false);
        setTooltip(null);
      }}
    >
      <svg
        ref={svgRef}
        width={width}
        height={height}
        onMouseDown={onMouseDown}
        onWheel={onWheel}
        style={{ display: 'block', background: '#1f2937' }}
      >
        <g transform={`translate(${pan.x}, ${pan.y}) scale(${scale})`}>
          {bgImage ? (
            <image
              x={0}
              y={0}
              width={map.width || width}
              height={map.height || height}
              xlinkHref={bgImage}
              preserveAspectRatio="xMidYMid meet"
              opacity={0.9}
            />
          ) : null}

          {map.links.map((link, idx) => {
            const source = nodeById[link.source];
            const target = nodeById[link.target];

            if (!source || !target) {
              return null;
            }

            return (
              <g key={`${link.source}-${link.target}-${idx}`}>
                <line
                  x1={source.x}
                  y1={source.y}
                  x2={target.x}
                  y2={target.y}
                  stroke={statusColor(link.status)}
                  strokeWidth={3}
                  opacity={0.9}
                />
                {link.label ? (
                  <text
                    x={(source.x + target.x) / 2}
                    y={(source.y + target.y) / 2 - 6}
                    textAnchor="middle"
                    fontSize={11}
                    fill="#d1d5db"
                  >
                    {link.label}
                  </text>
                ) : null}
              </g>
            );
          })}

          {map.nodes.map(node => {
            const radius = options.nodeRadius || 16;
            return (
              <g
                key={node.id}
                data-node-group="true"
                onMouseEnter={evt => {
                  const containerRect = (evt.currentTarget.ownerSVGElement as SVGSVGElement).getBoundingClientRect();
                  setTooltip({
                    node,
                    x: evt.clientX - containerRect.left + 12,
                    y: evt.clientY - containerRect.top + 12,
                  });
                }}
                onMouseMove={evt => {
                  const containerRect = (evt.currentTarget.ownerSVGElement as SVGSVGElement).getBoundingClientRect();
                  setTooltip({
                    node,
                    x: evt.clientX - containerRect.left + 12,
                    y: evt.clientY - containerRect.top + 12,
                  });
                }}
                onMouseLeave={() => setTooltip(null)}
                onClick={() => {
                  if (node.url) {
                    window.open(node.url, '_blank');
                  }
                }}
                style={{ cursor: node.url ? 'pointer' : 'default' }}
              >
                {node.icon ? (
                  <image
                    x={node.x - radius}
                    y={node.y - radius}
                    width={radius * 2}
                    height={radius * 2}
                    xlinkHref={node.icon}
                  />
                ) : (
                  <circle
                    cx={node.x}
                    cy={node.y}
                    r={radius}
                    fill={statusColor(node.status)}
                    stroke="#0b0f14"
                    strokeWidth={2}
                  />
                )}

                <circle
                  cx={node.x}
                  cy={node.y}
                  r={radius + 4}
                  fill="none"
                  stroke={statusColor(node.status)}
                  strokeWidth={1}
                  opacity={0.35}
                />

                {options.showLabels ? (
                  <text x={node.x} y={node.y - radius - 10} textAnchor="middle" fontSize={12} fill="#f3f4f6">
                    {node.name}
                  </text>
                ) : null}
              </g>
            );
          })}
        </g>
      </svg>

      {tooltip ? (
        <div
          style={{
            position: 'absolute',
            left: tooltip.x,
            top: tooltip.y,
            background: 'rgba(17, 24, 39, 0.96)',
            color: '#f9fafb',
            border: '1px solid #374151',
            borderRadius: '6px',
            padding: '8px 10px',
            pointerEvents: 'none',
            fontSize: '12px',
            minWidth: '140px',
            zIndex: 10,
            boxShadow: '0 2px 8px rgba(0,0,0,0.35)',
          }}
        >
          <div style={{ fontWeight: 600, marginBottom: '4px' }}>{tooltip.node.name}</div>
          <div>Status: {tooltip.node.status || 'unknown'}</div>
          {tooltip.node.description ? <div>{tooltip.node.description}</div> : null}
        </div>
      ) : null}
    </div>
  );
};

function statusColor(status?: string): string {
  switch ((status || 'unknown').toLowerCase()) {
    case 'ok':
      return '#56A64B';
    case 'warn':
    case 'warning':
      return '#FFB357';
    case 'critical':
    case 'down':
      return '#E02F44';
    default:
      return '#8E8E8E';
  }
}

function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value));
}
