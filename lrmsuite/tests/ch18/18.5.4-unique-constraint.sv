// lrm: 18.5.4
// expect: pass
module m;
  class C;
    rand bit [3:0] a, b, c;
    rand bit [3:0] arr [4];
    constraint u1 { unique {a, b, c}; }
    constraint u2 { unique {arr}; }
    constraint u3 { unique {a, arr[0], arr[1:2]}; }
  endclass
endmodule
