
module m;
    defparam n.p = '{1, 2};
endmodule

module n;
    parameter int p[2] = '{0, 0};

    $info("%p", p);
endmodule
