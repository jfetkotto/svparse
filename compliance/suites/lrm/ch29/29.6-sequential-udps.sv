// lrm: 29.6 29.5
// expect: pass
primitive latch (output reg q, input d, en);
  initial q = 1'b0;
  table
    1 1 : ? : 1;
    0 1 : ? : 0;
    ? 0 : ? : -;
  endtable
endprimitive
primitive dff (output reg q, input d, clk);
  table
    0 (01) : ? : 0;
    1 (01) : ? : 1;
    0 (0?) : 0 : 0;
    1 (0?) : 1 : 1;
    ? (10) : ? : -;
    * ? : ? : -;
  endtable
endprimitive
primitive dff2 (q, d, clk);
  output q; reg q;
  input d, clk;
  initial q = 1'bx;
  table
    0 r : ? : 0;
    1 (01) : ? : 1;
    1 p : 1 : 1;
    ? f : ? : -;
    ? n : ? : -;
  endtable
endprimitive
