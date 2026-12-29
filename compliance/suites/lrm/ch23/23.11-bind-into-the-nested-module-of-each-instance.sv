// lrm: 23.11 23.4
// expect: pass
module chk; endmodule
module o;
  module k; endmodule
  k z();
  bind k chk c();
endmodule
module top;
  o a(), b();
endmodule
