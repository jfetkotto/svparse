// lrm: 8.26.2
// expect: error
// kind: semantic
// error-line: 56
// A method declared 45 interface classes up a chain of interface classes
// that each extend the one before is not implemented by the class that
// implements the last.
interface class I0;
  pure virtual function void f();
endclass
interface class I1 extends I0; endclass
interface class I2 extends I1; endclass
interface class I3 extends I2; endclass
interface class I4 extends I3; endclass
interface class I5 extends I4; endclass
interface class I6 extends I5; endclass
interface class I7 extends I6; endclass
interface class I8 extends I7; endclass
interface class I9 extends I8; endclass
interface class I10 extends I9; endclass
interface class I11 extends I10; endclass
interface class I12 extends I11; endclass
interface class I13 extends I12; endclass
interface class I14 extends I13; endclass
interface class I15 extends I14; endclass
interface class I16 extends I15; endclass
interface class I17 extends I16; endclass
interface class I18 extends I17; endclass
interface class I19 extends I18; endclass
interface class I20 extends I19; endclass
interface class I21 extends I20; endclass
interface class I22 extends I21; endclass
interface class I23 extends I22; endclass
interface class I24 extends I23; endclass
interface class I25 extends I24; endclass
interface class I26 extends I25; endclass
interface class I27 extends I26; endclass
interface class I28 extends I27; endclass
interface class I29 extends I28; endclass
interface class I30 extends I29; endclass
interface class I31 extends I30; endclass
interface class I32 extends I31; endclass
interface class I33 extends I32; endclass
interface class I34 extends I33; endclass
interface class I35 extends I34; endclass
interface class I36 extends I35; endclass
interface class I37 extends I36; endclass
interface class I38 extends I37; endclass
interface class I39 extends I38; endclass
interface class I40 extends I39; endclass
interface class I41 extends I40; endclass
interface class I42 extends I41; endclass
interface class I43 extends I42; endclass
interface class I44 extends I43; endclass
interface class I45 extends I44; endclass
class C implements I45;
endclass
module m;
  C c;
endmodule
