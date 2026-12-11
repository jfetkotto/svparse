// lrm: 15.5.5 15.5.5.1 15.5.5.2 15.5.5.3
// expect: pass
module m;
  event a, b, c;
  bit r;
  initial begin
    a = b;
    a = null;
    r = (a == b);
    r = (a != null);
    r = (a === b);
    if (a) r = 1;
    if (!a) r = 0;
    b = a;
    a = b;
    c = a;
  end
endmodule
