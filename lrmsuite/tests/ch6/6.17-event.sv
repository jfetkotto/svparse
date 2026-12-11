// lrm: 6.17 15.5
// expect: pass
module m;
  event e, f;
  event g = e;
  initial begin
    -> e;
    ->> f;
    @(e);
    wait (e.triggered);
    f = e;
    f = null;
    if (e == g) $display("same");
    if (e != null) $display("not null");
  end
endmodule
