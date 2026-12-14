
module m(input CLK, input [7:0] D);
    wire [7:0] dD;
    wire dCLK, a, b;
    reg notif;
    specify
        $setuphold(posedge CLK, D[1], 1, 2, notif, , , dCLK, dD[1:1]);
        $setuphold(posedge CLK, D[2], 1, 2, notif, , , dCLK, m.a);
        $setuphold(posedge CLK, D[3], 1, 2, notif, , , dCLK, dD[3]);
        $setuphold(posedge CLK, D[4], 1, 2, notif, , , dCLK, {a, b});
        $setuphold(posedge CLK, D[5], 1, 2, notif, , , {a, b}, dD[5]);
        $recrem(posedge CLK, D[6], 1, 2, notif, , , {2{a}}, dD[6]);
    endspecify
endmodule
