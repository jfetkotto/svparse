// lrm: 8.30.5 8.30
// expect: pass
// get_id is a static method giving an object's unique id.
module m;
  class C; endclass
  C c;
  weak_reference #(C) w;
  longint id1, id2;
  initial begin
    c = new;
    id1 = weak_reference #(C)::get_id(c);
    id2 = weak_reference #(C)::get_id(c);
    if (id1 != id2) $error("get_id differs");
  end
endmodule
