// lrm: 29.8
// expect: pass
primitive p (output y, input a, b); table 0 0 : 0; 1 1 : 1; endtable endprimitive
module m;
  wire a, b, y, y2, y3;
  wire [3:0] v, w;
  p u1 (y, a, b);
  p #1 u2 (y2, a, b);
  p #(1, 2) u3 (y3, a, b);
  p (strong0, weak1) u4 (y, a, b);
  p u5 [3:0] (v, w, v);
  p (y, a, b);
endmodule
