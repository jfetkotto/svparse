
module m;
    localparam int arr[] = '{10, 20, 30};
    localparam int q[$] = arr.find_index() with (item.index() > 0);
    localparam int a[2][3] = '{'{1, 2, 3}, '{4, 5, 6}};
    localparam int b = a.sum with (item.index(2) == 0 ? 1 : 0);
endmodule
