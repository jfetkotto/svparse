
class B;
  int i;
endclass

class A;
  B b;
endclass

module top;
  A a;

  initial
    $display(a.b.i);

  logic [1:0] bits;
  logic       sel;
  always_comb bits[sel] = 1'b0;
endmodule
