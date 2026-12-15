// lrm: 6.16.7 6.16
// expect: pass
// icompare is compare ignoring case.
module m;
  localparam string S = "Hello";
  if (S.icompare("hELLO") != 0) $error("icompare");
  if (S.compare("hELLO") == 0) $error("compare is case sensitive");
endmodule
