
class root;
  function void info(int i); endfunction
endclass

module m;
  function void f(); top.info(1); endfunction
  root top = new;
endmodule

module n;
  function void f(); other.info(1); endfunction
  root other = new;
endmodule

module top;
  m m1();
endmodule

module other;
  function void info(string s, int j); endfunction
  n n1();
endmodule
