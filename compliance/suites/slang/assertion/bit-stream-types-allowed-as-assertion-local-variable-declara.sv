
module m;
    logic clk;
    sequence s;
        // Fixed unpacked array of integral - bit-stream type, should be allowed
        bit [11:0] ptr[2];
        // Packed struct of integral - also a bit-stream type
        struct packed { logic [7:0] a; logic [3:0] b; } ps;
        // Plain integral - always allowed
        int x;
        1;
    endsequence

    property p;
        bit [7:0] arr[4];
        1;
    endproperty
endmodule
