
module m;
    int narrow[bit [3:0]];
    int keyed[int];
    int byte_keyed[logic [7:0]];
    int rows[bit [7:0]][0:4];
    int wild[*][0:4];
    int wide[longint];
    int unsigned_keyed[bit [31:0]];
    typedef enum {A, B} two_state_e;
    typedef enum logic [1:0] {X0, X1} four_state_e;
    int by_enum[two_state_e];
    int by_four_state_enum[four_state_e];
    integer d;

    localparam string t1 = $typename($size(narrow));
    localparam string t2 = $typename($left(narrow));
    localparam string t3 = $typename($increment(byte_keyed));
    localparam string t4 = $typename($right(narrow));
    localparam string t5 = $typename($low(keyed));
    localparam string t6 = $typename($high(byte_keyed));
    localparam string t7 = $typename($increment(rows, 2));
    localparam string t8 = $typename($size(rows, 2));
    localparam string t9 = $typename($size(wild, 2));
    localparam string t10 = $typename($low(wide));
    localparam string t11 = $typename($right(unsigned_keyed));
    localparam string t12 = $typename($size(wide));
    localparam string t13 = $typename($low(wide, d));
    localparam string t14 = $typename($size(wide, d));
    localparam string t15 = $typename($low(keyed, d));
    localparam string t16 = $typename($low(by_enum));
    localparam string t17 = $typename($high(by_four_state_enum));
    localparam string t18 = $typename(four_state_e);

    function automatic integer size_of_sixteen();
        int a[bit [3:0]];
        for (int i = 0; i < 16; i++) a[i[3:0]] = i;
        return $size(a);
    endfunction

    function automatic integer increment_below();
        int a[bit [7:0]][0:4];
        return $increment(a, 2);
    endfunction

    function automatic integer low_of_empty();
        int a[int];
        return $low(a);
    endfunction

    function automatic byte low_of_negative();
        int a[byte];
        a[-3] = 1;
        a[7] = 2;
        return $low(a);
    endfunction

    function automatic integer right_of_signed();
        int a[int];
        return $right(a);
    endfunction

    localparam integer v1 = size_of_sixteen();
    localparam integer v2 = increment_below();
    localparam integer v3 = low_of_empty();
    localparam byte v4 = low_of_negative();
    localparam integer v5 = right_of_signed();
endmodule
