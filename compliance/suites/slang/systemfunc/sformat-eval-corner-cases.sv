
function string f1;
    return "%f %d";
endfunction

function string f2;
    return "%d";
endfunction

function string f3;
    return "%q";
endfunction

module m;
    int a[];
    int b;

    $info($sformatf(f1(), 3.2));
    $info($sformatf(f2(), ));
    $info($sformatf(f2(), 3, 4));
    $info($sformatf(f2(), a));
    $info($sformatf(f2(), b));
    $info($sformatf(f3(), b));
endmodule
