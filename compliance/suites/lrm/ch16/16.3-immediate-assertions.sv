// lrm: 16.3
// expect: pass
module m;
  logic a, b;
  initial begin
    assert (a);
    assert (a) else $error("a");
    assert (a) $display("ok"); else $error("bad");
    assume (a) else $error("x");
    cover (a) $display("hit");
    assert (a == b);
    lab: assert (a);
  end
  always_comb assert (a || !b);
  always_comb begin
    a1: assert (a) else $warning("w");
  end
endmodule
