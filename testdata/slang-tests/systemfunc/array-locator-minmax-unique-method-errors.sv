
module m;
    typedef struct { int a; } s_t;
    s_t s[];
    int a[];
    int wa[*];
    initial begin
        a.find();                          // missing with clause
        wa.find_index() with (item > 0);   // wildcard assoc + indexed
        s.min() with (item);               // iterExpr (struct) not comparable
        s.min();                           // element (struct) not comparable
        wa.unique_index() with (item > 0); // wildcard assoc + indexed unique
    end
endmodule
