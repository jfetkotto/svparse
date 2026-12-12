// lrm: 6.13
// expect: pass
// void is the return type of a function that returns nothing; it can be
// called as a statement, and a function's value discarded with a cast.
module m;
  int x;
  function void bump();
    x++;
  endfunction
  function int get();
    return x;
  endfunction
  initial begin
    bump();
    void'(get());
  end
endmodule
