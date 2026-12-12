// lrm: 6.16.11 6.16
// expect: pass
// itoa stores the representation of its argument in the string (the
// inverse of atoi).
module m;
  function automatic string f();
    string s;
    s.itoa(-42);
    return s;
  endfunction
  if (f() != "-42") $error("itoa gives %s", f());
endmodule
