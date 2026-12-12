// lrm: 15.5.5.2 15.5.5
// expect: pass
// An event variable may be set to null; triggering a null event does nothing.
module m;
  event e;
  initial begin
    e = null;
    -> e;
    if (e != null) $error("e is not null");
  end
endmodule
