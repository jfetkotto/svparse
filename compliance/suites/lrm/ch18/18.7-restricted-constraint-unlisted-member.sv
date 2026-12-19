// lrm: 18.7
// expect: error
// kind: semantic
// error-line: 12
// In a restricted constraint block a class property that is not listed is not
// in scope: zz resolves in the scope of the call, which declares none.
module m;
  class C; rand int y; int zz; endclass
  C c;
  int ok;
  initial begin
    c = new; ok = c.randomize() with (y) { y == zz; };
  end
endmodule
