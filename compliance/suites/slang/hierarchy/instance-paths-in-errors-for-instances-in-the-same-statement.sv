
module leaf;
    parameter p = 0;
    localparam string s = p;
endmodule

module top;
    leaf a (), b ();
    defparam a.p = "abc";

    leaf c [2] ();
    defparam c[0].p = "abc";
endmodule
