// lrm: 15.5.4
// expect: pass
module m;
  event a, b, c;
  initial begin
    wait_order (a, b, c);
    wait_order (a, b) $display("ok");
    wait_order (a, b) $display("ok"); else $display("bad");
  end
endmodule
