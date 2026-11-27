const fs=require('fs');
const {PDFParse}=require('pdf-parse');
(async()=>{
  const parser=new PDFParse({data:fs.readFileSync('data/A2-12_Math_tj_key.pdf')});
  await parser.load();
  const t=await parser.getText();
  fs.writeFileSync('data/_math_key_extracted.txt', t.text, 'utf8');
  console.log('pages', t.total);
  console.log('chars', t.text.length);
  await parser.destroy();
})();
