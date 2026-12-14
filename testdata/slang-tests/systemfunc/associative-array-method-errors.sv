
module m;
    int aa[string];
    int wild[*];
    string key;
    initial begin
        // AssocArrayDelete
        wild.delete(1, 2);   // too many args
        wild.delete(3.5);    // non-integral arg for wildcard
        aa.delete(key);      // valid delete with key (triggers bindArgument fallback for arr)
        aa.delete();         // valid delete all

        // AssocArrayExists
        aa.exists();         // too few args
        aa.exists("a", "b"); // too many args
        wild.exists(3.5);    // non-integral arg for wildcard

        // AssocArrayTraversal
        aa.first();          // too few args
        aa.first(key, 1);    // too many args
        wild.first(key);     // wildcard - AssociativeWildcardNotAllowed
    end
endmodule
