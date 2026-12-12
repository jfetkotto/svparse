// lrm: 8.30.2 8.30
// expect: pass
// new(obj) makes a weak reference to obj.
module m;
  class C; endclass
  C c;
  weak_reference #(C) w;
  longint id1, id2;
  initial begin
    c = new;
    w = new(c);
    if (w.get() != c) $error("new");
  end
endmodule
