
module leaf;
    parameter real p = 1.0;
    parameter q = 1;
endmodule

module top;
    leaf a ();
    defparam a.p = $sqrt(-1.0);
    defparam a.q = $sqrt(-1.0);
endmodule
