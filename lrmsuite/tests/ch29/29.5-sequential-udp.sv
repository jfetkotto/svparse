// lrm: 29.3.3 29.5 29.6 29.7 29.9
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
    ? (01) : ? : -;
    0 (01) : ? : 0;
    1 (01) : ? : 1;
    ? (10) : ? : -;
    * ? : ? : -;
    ? * : ? : -;
    ? (0?) : ? : -;
  endtable
endprimitive
primitive dff2 (q, d, clk);
  output q; reg q;
  input d, clk;
  initial q = 1'bx;
  table
    ? r : ? : -;
    1 (01) : ? : 1;
    ? f : ? : -;
    ? p : ? : -;
    ? n : ? : -;
  endtable
endprimitive
