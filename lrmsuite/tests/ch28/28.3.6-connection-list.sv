// lrm: 28.3.6 28.3
// expect: pass
// A gate's output terminals come first, then its inputs; an array of gates
// splits vector terminals across its instances.
module m;
  wire a, b, c, y;
  wire [3:0] v, w;
  buf b1 (y, a);
  bufif1 b2 (y, a, b);
  and g [3:0] (v, w, v);
endmodule
