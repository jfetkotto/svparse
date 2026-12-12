// lrm: 6.16.2 6.16
// expect: pass
// putc replaces one character; an index out of range or a zero character
// leaves the string unchanged.
module m;
  function automatic string f();
    string s = "Hello";
    s.putc(0, "J");
    s.putc(5, "!");
    s.putc(1, 0);
    return s;
  endfunction
  if (f() != "Jello") $error("putc gives %s", f());
endmodule
