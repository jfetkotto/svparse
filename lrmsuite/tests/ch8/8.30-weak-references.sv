// lrm: 8.30 8.30.2 8.30.3 8.30.4 8.30.5
// expect: pass
module m;
  class C; endclass
  C c, d;
  weak_reference #(C) w;
  int id;
  initial begin
    c = new;
    w = new(c);
    d = w.get();
    w.clear();
    id = weak_reference #(C)::get_id(c);
  end
endmodule
