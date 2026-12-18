
module m(input a);
    real p;
    specify
        $setup(posedge p &&& a, negedge a, 1);
        $period(edge [01, x1] p, 1);
    endspecify
endmodule
