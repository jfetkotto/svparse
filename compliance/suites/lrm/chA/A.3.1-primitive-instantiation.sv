// lrm: A.3.1
// expect: pass
// A gate instance has an optional name, strength, delay and array range, and
// several may share one statement.
module m;
  wire a, b, y, y2;
  wire [3:0] v;
  and (y, a, b);
  and u1 (y, a, b);
  and #1 u2 (y, a, b), u3 (y2, a, b);
  and u5 [3:0] (v, v, v);
endmodule
