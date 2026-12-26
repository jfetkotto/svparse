// lrm: 6.16 11.4.12.2
// expect: pass
// A replicated string literal needs no constant multiplier where a string is
// wanted (the "a = {i{"Hi"}}" of LRM 6.16).
module m;
  function automatic string rep(int n);
    return {n{"Hi"}};
  endfunction
  localparam string A = rep(2), B = rep(3), C = rep(0);
  if (A != "HiHi" || B != "HiHiHi" || C.len() != 0) $error("rep");
  int i = 2;
  string a;
  initial a = {i{"Hi"}};
endmodule
