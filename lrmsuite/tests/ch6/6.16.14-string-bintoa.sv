// lrm: 6.16.14 6.16
// expect: pass
// bintoa stores the representation of its argument in the string (the
// inverse of atobin).
module m;
  function automatic string f();
    string s;
    s.bintoa(5);
    return s;
  endfunction
  if (f() != "101") $error("bintoa gives %s", f());
endmodule
