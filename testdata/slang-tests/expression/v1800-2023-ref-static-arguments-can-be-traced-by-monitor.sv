
module m;
    task automatic t(ref static logic r);
        $monitor("r=%b", r);
    endtask
    task automatic u(ref logic r);
        $monitor("r=%b", r);
    endtask
endmodule
