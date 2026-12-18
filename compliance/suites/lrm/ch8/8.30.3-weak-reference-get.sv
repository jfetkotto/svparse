// lrm: 8.30.3 8.30
// expect: pass
// get() returns the referenced object while it lives.
module m;
  class C; endclass
  C c;
  weak_reference #(C) w;
  longint id1, id2;
  initial begin
    c = new;
    w = new(c);
    if (w.get() == null) $error("get");
  end
endmodule
