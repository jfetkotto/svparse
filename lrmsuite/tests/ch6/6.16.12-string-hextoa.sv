// lrm: 6.16.12 6.16
// expect: pass
// hextoa stores the representation of its argument in the string (the
// inverse of atohex).
module m;
  function automatic string f();
    string s;
    s.hextoa(255);
    return s;
  endfunction
  if (f() != "ff") $error("hextoa gives %s", f());
endmodule
