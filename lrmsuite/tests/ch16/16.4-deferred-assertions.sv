// lrm: 16.4 16.4.1
// expect: pass
module m;
  logic a, b;
  initial begin
    assert #0 (a) else $error("x");
    assert final (a) else $error("y");
    assume #0 (a);
    assume final (a);
    cover #0 (a) $display("hit");
    cover final (a);
  end
  always_comb assert #0 (a == b);
endmodule
