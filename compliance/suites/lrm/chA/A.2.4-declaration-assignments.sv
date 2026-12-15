// lrm: A.2.4
// expect: pass
// A declaration assignment initializes a variable or net, or allocates a
// dynamic array or class object.
module m;
  class C; endclass
  int i = 1;
  int d [] = new[3];
  C c = new;
  wire w = 1'b1;
  parameter int p [2] = '{1, 2};
endmodule
