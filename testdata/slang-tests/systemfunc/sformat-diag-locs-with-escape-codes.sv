
module m;
    $info($sformatf("""\x250d""", 3));

    int a[];
    initial begin
        string s;
        s = $sformatf("""\t\n %d \x250d \1 \xf""", a);
        s = $sformatf("""