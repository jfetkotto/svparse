// lrm: 6.16.15 6.16
// expect: pass
// realtoa stores the representation of its argument in the string (the
// inverse of atoreal).
module m;
  function automatic string f();
    string s;
    s.realtoa(2.5);
    return s;
  endfunction
  if (f() != "2.5") $error("realtoa gives %s", f());
endmodule
