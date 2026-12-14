
interface I;
endinterface

module n(I i);
  defparam top.p = 1;
endmodule

module m;
  I i[4]();
  n n1(i[1]);
endmodule

module top;
  if (1) begin: foo
    I i();
  end
  m m1();
  parameter p = 2;
endmodule
