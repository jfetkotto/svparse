// lrm: 23.11 23.4
// expect: pass
module chk #(int N = 1);
  if (N == 0) $error("bound");
endmodule
module o #(int P = 0);
  module k; endmodule
  k z();
  if (P) begin
    bind k chk #(P) c();
  end
endmodule
module top;
  o #(1) a();
  o #(0) b();
endmodule
