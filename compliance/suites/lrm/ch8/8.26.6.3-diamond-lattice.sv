// lrm: 8.26.6.3
// expect: pass
// Interface classes in 30 levels, each extending both of the level below, so
// that the class implementing the top two reaches I0 along 2^30 paths: one
// copy of what I0 declares is merged.
interface class I0;
  typedef int T;
  pure virtual function void f();
endclass
interface class P1 extends I0; endclass
interface class Q1 extends I0; endclass
interface class P2 extends P1, Q1; endclass
interface class Q2 extends P1, Q1; endclass
interface class P3 extends P2, Q2; endclass
interface class Q3 extends P2, Q2; endclass
interface class P4 extends P3, Q3; endclass
interface class Q4 extends P3, Q3; endclass
interface class P5 extends P4, Q4; endclass
interface class Q5 extends P4, Q4; endclass
interface class P6 extends P5, Q5; endclass
interface class Q6 extends P5, Q5; endclass
interface class P7 extends P6, Q6; endclass
interface class Q7 extends P6, Q6; endclass
interface class P8 extends P7, Q7; endclass
interface class Q8 extends P7, Q7; endclass
interface class P9 extends P8, Q8; endclass
interface class Q9 extends P8, Q8; endclass
interface class P10 extends P9, Q9; endclass
interface class Q10 extends P9, Q9; endclass
interface class P11 extends P10, Q10; endclass
interface class Q11 extends P10, Q10; endclass
interface class P12 extends P11, Q11; endclass
interface class Q12 extends P11, Q11; endclass
interface class P13 extends P12, Q12; endclass
interface class Q13 extends P12, Q12; endclass
interface class P14 extends P13, Q13; endclass
interface class Q14 extends P13, Q13; endclass
interface class P15 extends P14, Q14; endclass
interface class Q15 extends P14, Q14; endclass
interface class P16 extends P15, Q15; endclass
interface class Q16 extends P15, Q15; endclass
interface class P17 extends P16, Q16; endclass
interface class Q17 extends P16, Q16; endclass
interface class P18 extends P17, Q17; endclass
interface class Q18 extends P17, Q17; endclass
interface class P19 extends P18, Q18; endclass
interface class Q19 extends P18, Q18; endclass
interface class P20 extends P19, Q19; endclass
interface class Q20 extends P19, Q19; endclass
interface class P21 extends P20, Q20; endclass
interface class Q21 extends P20, Q20; endclass
interface class P22 extends P21, Q21; endclass
interface class Q22 extends P21, Q21; endclass
interface class P23 extends P22, Q22; endclass
interface class Q23 extends P22, Q22; endclass
interface class P24 extends P23, Q23; endclass
interface class Q24 extends P23, Q23; endclass
interface class P25 extends P24, Q24; endclass
interface class Q25 extends P24, Q24; endclass
interface class P26 extends P25, Q25; endclass
interface class Q26 extends P25, Q25; endclass
interface class P27 extends P26, Q26; endclass
interface class Q27 extends P26, Q26; endclass
interface class P28 extends P27, Q27; endclass
interface class Q28 extends P27, Q27; endclass
interface class P29 extends P28, Q28; endclass
interface class Q29 extends P28, Q28; endclass
interface class P30 extends P29, Q29; endclass
interface class Q30 extends P29, Q29; endclass
class C implements P30, Q30;
  virtual function void f(); endfunction
endclass
module m;
  C c;
  initial begin
    c = new;
    c.f();
  end
endmodule
