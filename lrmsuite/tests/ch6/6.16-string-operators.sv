// lrm: 6.16 11.10
// expect: pass
// Strings concatenate with {}, repeat with {n{}}, compare and index.
module m;
  string a = "ab", b = "cd", c;
  bit eq;
  byte ch;
  initial begin
    c = {a, b};
    c = {a, "x", b};
    c = {3{a}};
    eq = (a == b);
    eq = (a != b);
    eq = (a < b);
    eq = (a >= b);
    ch = a[0];
    a[1] = "z";
    c = a;
    c = "literal";
  end
endmodule
