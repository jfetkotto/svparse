
module leaf; parameter Q = 0; endmodule

module elem1;
    leaf l();
    defparam top.arr1[1].l.Q = 6;
endmodule

module elem2;
    leaf l();
    defparam l.Q = 7;
endmodule

module elem3;
    leaf l();
    defparam top.arr3[0][1].l.Q = 8;
endmodule

module top;
    elem1 arr1[1:0] ();
    elem2 arr2[1:0] ();
    elem3 arr3[1:0][1:0] ();
    defparam arr1[0].l.Q = 5;
endmodule
