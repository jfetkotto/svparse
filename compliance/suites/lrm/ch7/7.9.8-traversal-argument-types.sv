// lrm: 7.9.8
// expect: pass
// The argument of first, last, next and prev is a variable of the index type,
// or of a type the index converts to without loss.
module m;
  int a [int];
  int b [byte];
  int i; longint l; byte by;
  int n;
  initial begin
    n = a.first(i);
    n = b.first(by);
    n = b.next(by);
  end
endmodule
