
module m;
    int a[];
    int wa[*];
    initial begin
        a.find() with (item.index(1, 2) > 0);  // too many args for index
        a.find() with (item.index(3.5) > 0);   // non-integral arg for index
        wa.find_index() with (item > 0);        // wildcard assoc + indexed
    end
endmodule
