import re, os, shutil, struct, sys
from xml.sax.saxutils import escape

S = os.environ.get('REPORT_WORKDIR', '/tmp/raasta-report')  # copy src/* and the converted screenshots (img/) here, then run
T = S + '/tpl'
UML = '/home/adeen/Documents/SDA-Project/docs/uml/rendered'
doc = open(T + '/word/document.xml', encoding='utf-8').read()

def must(old, new, count=1):
    global doc
    assert doc.count(old) >= 1, old[:80]
    doc = doc.replace(old, new, count)

# ---------- cover page ----------
must('<w:r><w:t>Lab</w:t></w:r><w:r><w:rPr><w:spacing w:val="1"/></w:rPr><w:t xml:space="preserve"> </w:t></w:r><w:r><w:t>Journal-</w:t></w:r><w:r w:rsidR="00561F8B"><w:rPr><w:spacing w:val="-5"/></w:rPr><w:t>01</w:t></w:r>',
     '<w:r><w:t>Project Report</w:t></w:r>')
must('<w:t>STUDENT NAME</w:t>', '<w:t>' + '</w:t></w:r><w:r><w:br/></w:r><w:r><w:t>'.join([
    'Malik Adeen Rizwan  (01-134232-095)', 'Muhammed Waiz Ahemd  (01-134232-142)', 'Muhammed Anas Gillani  (01-134232-112)']) + '</w:t>')
must('<w:t>Enrollment</w:t>', '<w:t></w:t>')
must('<w:t>BSCS-</w:t></w:r><w:r w:rsidR="00561F8B"><w:rPr><w:rFonts w:ascii="Times New Roman"/><w:b/><w:spacing w:val="-5"/></w:rPr><w:t>1C</w:t>',
     '<w:t>BSCS-7B</w:t></w:r><w:r w:rsidR="00561F8B"><w:rPr><w:rFonts w:ascii="Times New Roman"/><w:b/><w:spacing w:val="-5"/></w:rPr><w:t></w:t>')

# ---------- page 2 ----------
must('<w:t>Lab</w:t></w:r><w:r><w:rPr><w:rFonts w:ascii="Times New Roman"/><w:b/><w:spacing w:val="-1"/><w:sz w:val="36"/></w:rPr><w:t xml:space="preserve"> </w:t></w:r><w:r w:rsidR="00561F8B"><w:rPr><w:rFonts w:ascii="Times New Roman"/><w:b/><w:spacing w:val="-5"/><w:sz w:val="36"/></w:rPr><w:t>#01</w:t>',
     '<w:t>Semester Project (Assignment #4)</w:t>')
must('<w:t xml:space="preserve">Introduction to </w:t>', '<w:t xml:space="preserve">Raasta: Parcel Tracking </w:t>')
must('<w:t>Eclipse IDE &amp; Java</w:t>', '<w:t>&amp; Delivery System</w:t>')

objectives = [
    'Analyse the requirements of a courier system for Islamabad and Rawalpindi.',
    'Model it in PlantUML: use case, class, sequence, activity and state diagrams.',
    'Design and justify an event-driven architecture and reflect it in the code.',
    'Implement five design patterns: Factory Method, Adapter, Observer, State, Strategy.',
    'Build a working prototype: booking, assignment, rider workflow and live tracking.',
]
m = re.search(r'(<w:p [^>]*>(?:(?!<w:p ).)*?<w:numId w:val="8"/>.*?)<w:t>Revision of OOP concepts</w:t>(.*?</w:p>)', doc, re.S)
bullet_tpl = (m.group(1), m.group(2))
start = doc.rfind('<w:p ', 0, m.start(0) + 5)
whole = doc[m.start(1):m.end(2)]
new = ''.join(bullet_tpl[0] + '<w:t>' + escape(o) + '</w:t>' + bullet_tpl[1] for o in objectives)
doc = doc.replace(whole, new, 1)
# drop 4 of the 6 empty spacer paragraphs after the objectives so page 2 still fits
for pid in ['2337EED6', '33D258F7', '27ABD1AD', '05979A71', '3D3A2713', '7AF9D559', '303CB2C1', '2A266FE2']:
    doc = re.sub(r'<w:p w14:paraId="%s"[^>]*>.*?</w:p>' % pid, '', doc, count=1, flags=re.S)

must('<w:t>Eclipse</w:t>', '<w:t>Go 1.27, PostgreSQL 16, React 19 + TypeScript (Vite), Google Maps JavaScript API, Docker, PlantUML, k6</w:t>')
must('<w:t>01</w:t></w:r><w:r w:rsidR="007D5D93"><w:rPr><w:rFonts w:ascii="Times New Roman"/><w:b/><w:vertAlign w:val="superscript"/></w:rPr><w:t>st</w:t>',
     '<w:t>12</w:t></w:r><w:r w:rsidR="007D5D93"><w:rPr><w:rFonts w:ascii="Times New Roman"/><w:b/><w:vertAlign w:val="superscript"/></w:rPr><w:t>th</w:t>')
must('<w:t>September</w:t>', '<w:t>December</w:t>')

# ---------- body builders ----------
RF = '<w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:cs="Times New Roman"/>'
def runs(text, size=24, bold=False, italic=False, color=None):
    out = []
    for i, part in enumerate(re.split(r'\*\*', text)):
        if not part:
            continue
        b = bold or (i % 2 == 1)
        parts = re.split(r'`', part)
        for j, seg in enumerate(parts):
            if not seg:
                continue
            code = j % 2 == 1
            rpr = ('<w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas"/>' if code else RF) + \
                  ('<w:b/>' if b else '') + ('<w:i/>' if italic else '') + \
                  (f'<w:color w:val="{color}"/>' if color else '') + \
                  f'<w:sz w:val="{size - 2 if code else size}"/><w:szCs w:val="{size - 2 if code else size}"/>'
            out.append(f'<w:r><w:rPr>{rpr}</w:rPr><w:t xml:space="preserve">{escape(seg)}</w:t></w:r>')
    return ''.join(out)

body = []
def P(text, jc='both', before=0, after=120, size=24, bold=False, italic=False, color=None, keep=False, ind=None):
    ppr = f'<w:spacing w:before="{before}" w:after="{after}" w:line="276" w:lineRule="auto"/>' + \
          (f'<w:ind w:left="{ind}"/>' if ind else '') + f'<w:jc w:val="{jc}"/>' + ('<w:keepNext/>' if keep else '')
    body.append(f'<w:p><w:pPr>{"<w:keepNext/>" if keep else ""}{ppr.replace("<w:keepNext/>","")}</w:pPr>{runs(text, size, bold, italic, color)}</w:p>')
def TASK(text, brk=False):
    pb = '<w:pageBreakBefore/>' if brk else ''
    body.append(f'<w:p><w:pPr><w:keepNext/>{pb}<w:spacing w:before="360" w:after="200"/><w:jc w:val="left"/></w:pPr>{runs(text, 28, True)}</w:p>')
def H(text):
    body.append(f'<w:p><w:pPr><w:keepNext/><w:spacing w:before="240" w:after="100"/></w:pPr>{runs(text, 26, True)}</w:p>')
def H3(text):
    body.append(f'<w:p><w:pPr><w:keepNext/><w:spacing w:before="160" w:after="60"/></w:pPr>{runs(text, 24, True)}</w:p>')
def LABEL(text):
    body.append(f'<w:p><w:pPr><w:keepNext/><w:spacing w:before="160" w:after="80"/><w:jc w:val="both"/></w:pPr>{runs(text, 24, True)}</w:p>')
def B(items):
    for it in items:
        body.append(f'<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="8"/></w:numPr><w:spacing w:before="0" w:after="60"/><w:jc w:val="both"/></w:pPr>{runs(it)}</w:p>')
def CODE(src, title=None):
    if title:
        body.append(f'<w:p><w:pPr><w:keepNext/><w:spacing w:before="120" w:after="40"/></w:pPr>{runs(title, 20, italic=True, color="555555")}</w:p>')
    lines = src.strip('\n').split('\n')
    for k, ln in enumerate(lines):
        ln = ln.replace('\t', '    ')
        keep = '<w:keepNext/>' if k < len(lines) - 1 else ''
        body.append('<w:p><w:pPr>' + keep + '<w:shd w:val="clear" w:color="auto" w:fill="F2F2F2"/><w:spacing w:before="0" w:after="0" w:line="240" w:lineRule="auto"/><w:ind w:left="113" w:right="113"/></w:pPr>'
                    f'<w:r><w:rPr><w:rFonts w:ascii="Consolas" w:hAnsi="Consolas" w:cs="Consolas"/><w:sz w:val="17"/><w:szCs w:val="17"/></w:rPr><w:t xml:space="preserve">{escape(ln) if ln else " "}</w:t></w:r></w:p>')
    body.append('<w:p><w:pPr><w:spacing w:before="0" w:after="80"/></w:pPr></w:p>')

def TABLE(rows, widths):
    tw = sum(widths)
    grid = ''.join(f'<w:gridCol w:w="{w}"/>' for w in widths)
    out = [f'<w:tbl><w:tblPr><w:tblW w:w="{tw}" w:type="dxa"/><w:tblBorders>' +
           ''.join(f'<w:{s} w:val="single" w:sz="4" w:space="0" w:color="808080"/>' for s in ['top', 'left', 'bottom', 'right', 'insideH', 'insideV']) +
           '</w:tblBorders><w:tblLayout w:type="fixed"/><w:tblCellMar><w:top w:w="40" w:type="dxa"/><w:left w:w="80" w:type="dxa"/><w:bottom w:w="40" w:type="dxa"/><w:right w:w="80" w:type="dxa"/></w:tblCellMar></w:tblPr>'
           f'<w:tblGrid>{grid}</w:tblGrid>']
    for i, r in enumerate(rows):
        hdr = i == 0
        trpr = '<w:trPr><w:cantSplit/>' + ('<w:tblHeader/>' if hdr else '') + '</w:trPr>'
        cells = []
        for c, w in zip(r, widths):
            shd = '<w:shd w:val="clear" w:color="auto" w:fill="D9D9D9"/>' if hdr else ''
            cells.append(f'<w:tc><w:tcPr><w:tcW w:w="{w}" w:type="dxa"/>{shd}</w:tcPr>'
                         f'<w:p><w:pPr>{"<w:keepNext/>" if (len(rows) <= 9 and i < len(rows) - 1) else ""}<w:spacing w:before="0" w:after="0"/></w:pPr>{runs(c, 20, bold=hdr)}</w:p></w:tc>')
        out.append(f'<w:tr>{trpr}{"".join(cells)}</w:tr>')
    out.append('</w:tbl>')
    body.append(''.join(out))
    body.append('<w:p><w:pPr><w:spacing w:before="0" w:after="120"/></w:pPr></w:p>')

images = []
fig = [0]
def IMG(name, caption, max_w_in=6.2, max_h_in=8.3):
    path = name if name.startswith('/') else f'{UML}/{name}.png'
    name = os.path.splitext(os.path.basename(path))[0]
    with open(path, 'rb') as f:
        w, h = struct.unpack('>II', f.read(24)[16:24])
    # native size at 96 dpi, scaled down to fit the text area
    win, hin = w / 96, h / 96
    s = min(1, max_w_in / win, max_h_in / hin)
    cx, cy = int(win * s * 914400), int(hin * s * 914400)
    idx = len(images) + 1
    rid = f'rIdUml{idx}'
    images.append((rid, name, path))
    fig[0] += 1
    did = 100 + idx
    drawing = (f'<w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="{cx}" cy="{cy}"/>'
               f'<wp:docPr id="{did}" name="{name}" descr="{escape(caption)}"/>'
               '<wp:cNvGraphicFramePr><a:graphicFrameLocks xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" noChangeAspect="1"/></wp:cNvGraphicFramePr>'
               '<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">'
               f'<pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="{did}" name="{name}.png"/><pic:cNvPicPr/></pic:nvPicPr>'
               f'<pic:blipFill><a:blip r:embed="{rid}"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>'
               f'<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="{cx}" cy="{cy}"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic>'
               '</a:graphicData></a:graphic></wp:inline></w:drawing>')
    body.append(f'<w:p><w:pPr><w:keepNext/><w:spacing w:before="120" w:after="40"/><w:jc w:val="center"/></w:pPr><w:r>{drawing}</w:r></w:p>')
    body.append(f'<w:p><w:pPr><w:spacing w:before="0" w:after="200"/><w:jc w:val="center"/></w:pPr>{runs(f"Figure {fig[0]}: {caption}", 20, italic=True)}</w:p>')

def SHOT(caption):
    fig[0] += 1
    body.append('<w:p><w:pPr><w:keepNext/><w:pBdr>' + ''.join(f'<w:{s} w:val="dashed" w:sz="6" w:space="4" w:color="999999"/>' for s in ['top', 'left', 'bottom', 'right']) +
                '</w:pBdr><w:spacing w:before="200" w:after="0" w:line="240" w:lineRule="auto"/><w:ind w:left="567" w:right="567"/><w:jc w:val="center"/></w:pPr>' +
                runs('[Insert screenshot here]', 22, italic=True, color='808080') + '</w:p>')
    body.append(f'<w:p><w:pPr><w:spacing w:before="40" w:after="200"/><w:jc w:val="center"/></w:pPr>{runs(f"Figure {fig[0]}: {caption}", 20, italic=True)}</w:p>')

exec(open(S + '/content.py', encoding='utf-8').read())

# ---------- replace the Lab Tasks block ----------
i = doc.find('<w:t>Lab Task</w:t>')
ps = doc.rfind('<w:p ', 0, i)
pe = doc.find('</w:p>', i) + len('</w:p>')
heading = doc[ps:pe].replace('<w:t>Lab Task</w:t>', '<w:t>Project Tasks</w:t>').replace(
    '<w:r w:rsidR="00803343" w:rsidRPr="007D5D93"><w:rPr><w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:cs="Times New Roman"/><w:b/><w:sz w:val="28"/><w:szCs w:val="28"/><w:u w:val="single"/></w:rPr><w:t>s</w:t></w:r>', '')
end = doc.rfind('<w:sectPr')
doc = doc[:ps] + heading + ''.join(body) + doc[end:]
# first TASK must not force a page break right after the "Project Tasks" heading
# (only References forces a page break now)

open(T + '/word/document.xml', 'w', encoding='utf-8').write(doc)

# ---------- media, rels, content types ----------
os.makedirs(T + '/word/media', exist_ok=True)
rels = open(T + '/word/_rels/document.xml.rels', encoding='utf-8').read()
for rid, name, path in images:
    shutil.copy(path, f'{T}/word/media/uml-{name}.png')
    rels = rels.replace('</Relationships>', f'<Relationship Id="{rid}" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/uml-{name}.png"/></Relationships>')
open(T + '/word/_rels/document.xml.rels', 'w', encoding='utf-8').write(rels)
ct = open(T + '/[Content_Types].xml', encoding='utf-8').read()
if 'Extension="png"' not in ct:
    ct = ct.replace('<Default ', '<Default Extension="png" ContentType="image/png"/><Default ', 1)
open(T + '/[Content_Types].xml', 'w', encoding='utf-8').write(ct)
print('ok', len(images), 'images', fig[0], 'figures')
