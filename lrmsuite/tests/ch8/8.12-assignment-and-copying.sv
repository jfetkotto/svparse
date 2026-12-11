// lrm: 8.12
// expect: pass
// Assignment copies the handle; "new obj" makes a shallow copy.
module m;
  class C; int x; endclass
  C a, b, c;
  initial begin
    a = new;
    b = a;
    c = new a;
  end
endmodule
