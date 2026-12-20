// lrm: 8.25 6.20.2
// expect: error
// kind: semantic
// error-line: 13
// A parameter declared signed with no range takes the range of its final
// value (6.20.2): given 4'd5 it is 4 bits, given 5 it is 32, so the value
// types do not match and the specializations are two types (8.25 b).
module m;
  class S #(parameter signed N = 0); int v = N; endclass
  S #(4'd5) a; S #(4'sd5) b; S #(5) c;
  initial begin
    a = new; b = a;
    c = a;
  end
endmodule
