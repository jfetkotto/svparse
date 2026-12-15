
module m #(parameter P);
  module n;
    int i;
  endmodule
  if (P == 2) begin : blk
    bind n foo f();
  end
  n n1();
endmodule

module foo;
  $info("%m");
endmodule

module top;
  m #(1) m1();
  m #(2) m2();
endmodule
