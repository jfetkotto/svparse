// lrm: 18.13.5 18.13
// expect: pass
// set_randstate restores a saved state, so the next values repeat.
module m;
  class C; function int r(); return $urandom; endfunction endclass
  initial begin
    C c = new;
    string s = c.get_randstate();
    int x = c.r();
    c.set_randstate(s);
    if (c.r() != x) $error("state not restored");
  end
endmodule
