
module j;
endmodule

module k;
    j j1();
endmodule

module m;
    k k1();

    int foo;
    initial begin
        $printtimescale(m.k1.j1); // ok
        $printtimescale(5);
        $printtimescale(m.k1.j1, 5);
        $printtimescale(foo);
        $printtimescale($root);
        $printtimescale($unit);
    end

    initial begin
        foo = $timeunit;
        foo = $timeunit(5);
        foo = $timeprecision(m.k1.j1);
        foo = $timeprecision(m.k1.j1, 5);
        foo = $timeprecision(foo);
        foo = $timeunit($root);
        foo = $timeunit($unit);
    end

endmodule
