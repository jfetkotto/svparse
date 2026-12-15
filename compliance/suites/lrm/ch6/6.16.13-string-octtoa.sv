// lrm: 6.16.13 6.16
// expect: pass
// octtoa stores the representation of its argument in the string (the
// inverse of atooct).
module m;
  function automatic string f();
    string s;
    s.octtoa(8);
    return s;
  endfunction
  if (f() != "10") $error("octtoa gives %s", f());
endmodule
