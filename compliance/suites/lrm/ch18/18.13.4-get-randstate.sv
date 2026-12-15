// lrm: 18.13.4 18.13
// expect: pass
// get_randstate returns an object's random state as a string.
module m;
  class C; function int r(); return $urandom; endfunction endclass
  initial begin
    C c = new;
    string s = c.get_randstate();
    if (s.len() == 0) $error("empty state");
  end
endmodule
