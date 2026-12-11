// lrm: 19.5.2
// expect: pass
module m (input logic [3:0] v);
  covergroup cg;
    coverpoint v {
      bins t1 = (1 => 2);
      bins t2 = (1 => 2 => 3);
      bins t3 = (1, 2 => 3, 4);
      bins t4 = (1 [* 3]);
      bins t5 = (1 [* 2:4] => 5);
      bins t6 = (1 [-> 2] => 3);
      bins t7 = (1 [= 2] => 3);
      bins t8[] = (1 => 2), (3 => 4);
      bins t9 = (1 => [2:5]);
      bins t10 = default sequence;
    }
  endgroup
endmodule
