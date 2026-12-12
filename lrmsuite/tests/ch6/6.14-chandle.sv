// lrm: 6.14
// expect: pass
// A chandle holds a C pointer; it can be assigned, compared with another
// chandle or null, and used as a condition.
module m;
  chandle h, k;
  initial begin
    h = null;
    k = h;
    if (h == k) $display("equal");
    if (h != null) $display("set");
    if (h) $display("true");
    if (!h) $display("false");
  end
endmodule
