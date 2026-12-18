
module m;
    int arr[];
    int aa[string];

    localparam int q1[$] = arr.find() with (item > 0);    // null arr in find eval
    localparam int q2[$] = arr.min();                     // null arr in min eval
    localparam int q3[$] = arr.unique();                  // null arr in unique eval
    localparam int p4 = aa.num();                     // null val in size eval
endmodule
