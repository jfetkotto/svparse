
module m;
    initial begin
        $assertcontrol(4, , , 0);
        $assertcontrol(3, , 7);
        $assertcontrol(3, 15, , 1, m);
        $assertcontrol(3, 15, 7, 1, );
        $assertoff(, m);
    end
endmodule
