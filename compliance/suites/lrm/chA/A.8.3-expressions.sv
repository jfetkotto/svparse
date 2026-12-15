// lrm: A.8.3
// expect: pass
// Conditional, inside, operator assignment and increment expressions.
module m;
  int a, b, c, d;
  int arr [4];
  logic [7:0] v;
  string s;
  real r;
  initial begin
    a = b ? c : d;
    a = a ? b : c ? d : a;
    a = b inside {1, [2:3]};
    a = a++ + 1; a = (a = 2);
  end
endmodule
