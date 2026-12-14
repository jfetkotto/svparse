
typedef logic [7:0] RT[2];

function RT f1;
    return '{0:8, 1:9, default:'{default:foo}};
endfunction

function RT f2;
    return '{0:8, 1:9, default:'{-1{foo}}};
endfunction

$static_assert($sformatf("%p", f1()) == "'{8, 9}");
$static_assert($sformatf("%p", f2()) == "'{8, 9}");
