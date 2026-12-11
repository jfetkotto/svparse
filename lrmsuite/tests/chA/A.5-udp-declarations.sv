// lrm: A.5.1 A.5.2 A.5.3 A.5.4
// expect: pass
primitive c1 (output y, input a, b);
  table 0 0 : 0; 0 1 : 1; 1 ? : x; endtable
endprimitive
primitive c2 (y, a); output y; input a; table 0 : 1; 1 : 0; endtable endprimitive
primitive s1 (output reg q, input d, clk);
  initial q = 0;
  table
    ? (01) : ? : -;
    0 (01) : ? : 0;
    1 (01) : ? : 1;
    * ? : ? : -;
  endtable
endprimitive
primitive s2 (q, d, clk);
  output q; reg q; input d, clk;
  initial q = 1'bx;
  table
    ? r : ? : -;
    ? f : ? : -;
    ? p : ? : -;
    ? n : ? : -;
    b b : ? : -;
    ? (x1) : ? : 1;
  endtable
endprimitive
module m; wire y, a, b; c1 u (y, a, b); endmodule
