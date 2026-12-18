
module m;
    struct packed { logic a; } s1;
    struct packed { logic a; } s2;
    struct packed { logic b; } s3;

    assign s1 = s2;
    assign s2 = s3;
endmodule
