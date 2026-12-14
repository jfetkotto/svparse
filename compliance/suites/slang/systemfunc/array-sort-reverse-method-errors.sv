
module m;
    typedef struct { int a; string b; } s_t;
    int a[];
    s_t s[];
    initial begin
        s.sort() with (item);  // iterExpr type (struct) not comparable
        s.sort();              // element type (struct) not comparable
        a.reverse(1);         // too many args for reverse
    end
endmodule
