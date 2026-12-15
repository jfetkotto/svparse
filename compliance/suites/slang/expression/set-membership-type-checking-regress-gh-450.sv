
string val;
function compare(string attr[$]);
    if (val inside {attr}) begin
    end
endfunction
function compare_singular(string attr1, string attr2);
    if (val inside {attr1, attr2}) begin
    end
endfunction
