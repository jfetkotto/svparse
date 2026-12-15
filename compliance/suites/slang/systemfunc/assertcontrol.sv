
module m;
    int foo[];
    initial begin : asdf
        $asserton;
        $assertpasson(3);
        $assertpassoff(4, asdf);
        $assertoff;
        $assertkill(1, m.foo); // error, not scope
        $assertfailon(foo); // error
        $assertfailoff(1, 2); // error
        $assertnonvacuouson();
        $assertvacuousoff(1, m.asdf);

        $assertcontrol(1, 2, 3, 4, m.asdf);
        $assertcontrol(); // error
    end
endmodule
