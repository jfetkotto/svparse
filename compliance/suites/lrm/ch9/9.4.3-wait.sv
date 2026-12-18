// lrm: 9.4.3
// expect: pass
module m;
  logic a, b;
  initial begin
    wait (a);
    wait (a == 1'b1) b = 1;
    wait (a && b) begin b = 0; end
    wait (a) ;
  end
endmodule
