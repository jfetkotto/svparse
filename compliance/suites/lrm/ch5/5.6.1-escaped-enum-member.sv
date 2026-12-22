// lrm: 5.6.1 6.19
// expect: pass
// An enum member declared escaped is one name with its plain spelling: an
// enum type shared by two variables declares it once, and either spelling
// names it.
module m;
  enum {\EA , EB} e1, e2;
  typedef enum {\TA = 3, TB} t_e;
  t_e e3 = TA;
  if (\TA != 3 || TB != 4) $error("enum member values");
  initial begin e1 = EA; e2 = \EB ; e3 = \TB ; end
endmodule
