import { describe, expect, it } from 'vitest';
import { parseLine, splitSections } from './sections';

const VI = [
  'Tổng quan',
  'Mức đáp ứng tiêu chí của phong cách',
  'Kỹ thuật',
  'Rủi ro',
  'Điều cần theo dõi',
  'Lưu ý khi dùng ký quỹ',
  'Nguyên tắc quản trị rủi ro chung',
];
const EN = [
  'Overview',
  "Fit with the style's criteria",
  'Technicals',
  'Risks',
  'What to watch',
  'General risk-management principles',
];

const vi = `Tổng quan
Dữ liệu gồm 246 phiên. Lưu ý: chỉ có giá.

Mức đáp ứng tiêu chí của phong cách
Xu hướng ngắn hạn: đáp ứng một phần. Giá cao hơn SMA20 2,8%.
1. **Động lượng**: một phần.

Rủi ro
- ATR 3,7%.

**Lưu ý khi dùng ký quỹ**
Lỗ được khuếch đại.

Nguyên tắc quản trị rủi ro chung
Nhà đầu tư dài hạn thường đa dạng hoá danh mục.`;

describe('splitSections', () => {
  it('splits on the headings the server sent, with ids that follow the margin section', () => {
    const s = splitSections(vi, VI);
    expect(s?.map((x) => x.id)).toEqual(['overview', 'criteria', 'risks', 'margin', 'principles']);
    expect(s?.[3].heading).toBe('Lưu ý khi dùng ký quỹ');
    expect(s?.[1].lines[0]).toEqual({
      kind: 'item',
      label: 'Xu hướng ngắn hạn',
      text: 'đáp ứng một phần. Giá cao hơn SMA20 2,8%.',
    });
    expect(s?.[1].lines[1]).toEqual({ kind: 'item', label: 'Động lượng', text: 'một phần.' });
    expect(s?.[2].lines[0]).toEqual({ kind: 'item', text: 'ATR 3,7%.' });
  });

  it('keeps a prose sentence with a colon as a sentence outside the criteria section', () => {
    const s = splitSections(vi, VI);
    expect(s?.[0].lines[0]).toEqual({ kind: 'text', text: 'Dữ liệu gồm 246 phiên. Lưu ý: chỉ có giá.' });
  });

  it('shows the canonical heading even when the model decorates it', () => {
    const s = splitSections(
      '## 1. Overview:\nA.\n**Risks**\n- B\nGeneral risk-management principles\nC.',
      EN,
    );
    expect(s?.map((x) => x.heading)).toEqual(['Overview', 'Risks', 'General risk-management principles']);
    expect(s?.map((x) => x.id)).toEqual(['overview', 'risks', 'principles']);
  });

  it('falls back (null) when the model did not use the headings', () => {
    expect(splitSections('Just one paragraph.\nAnother.', VI)).toBeNull();
    expect(splitSections('Overview\nA\nRisks\nB', [])).toBeNull();
  });

  it('keeps a time or a number before a colon as plain text', () => {
    expect(parseLine('- Phiên 14:30 có khối lượng lớn', 'technicals')).toEqual({
      kind: 'item',
      text: 'Phiên 14:30 có khối lượng lớn',
    });
  });
});

describe('admin conclusion', () => {
  it('gives the last heading the conclusion id and keeps its lines as written', () => {
    const headings = [
      'Tổng quan',
      'Mức đáp ứng tiêu chí của phong cách',
      'Kỹ thuật',
      'Rủi ro',
      'Điều cần theo dõi',
      'Nguyên tắc quản trị rủi ro chung',
      'Kết luận',
    ];
    const text = headings
      .map((h) => `${h}\nnội dung`)
      .join('\n')
      .replace('Kết luận\nnội dung', 'Kết luận\nChưa nên mua\n- RSI: 27.4 (phiên cuối)');
    const s = splitSections(text, headings)!;
    expect(s.map((x) => x.id).slice(-2)).toEqual(['principles', 'conclusion']);
    expect(s[6].lines[1]).toEqual({ kind: 'item', text: 'RSI: 27.4 (phiên cuối)' });
  });
});
