// lrm: 6.16 6.22.4 11.2.1 11.4.12.2
// expect: error
// kind: semantic
// error-line: 14 15 16
package pk;
  int n = 2;
endpackage
module m (input int p);
  const int c = 2;
  bit [15:0] r;
  // None of these multipliers is a constant expression, so what they repeat is
  // a string and no vector.
  initial begin
    r = {p{"Hi"}};
    r = {pk::n{"Hi"}};
    r = {c{"Hi"}};
  end
endmodule
