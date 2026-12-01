func gcd(a, b int) int {
    a, b = max(a, b), min(a, b)
    for b > 0 {
        a, b = b, a % b
    }

    return a
}

func lcm(a, b int) int {
    return (a * b) / gcd(a, b)
}


func nthUglyNumber(n int, a int, b int, c int) int {
    /*
    Math + binary search
    LCM, GCD, Pigeonhole principle + binary search

    */
    
    var count func(x int) int

    count = func(x int) int {
        a_m := x/a
        b_m := x/b
        c_m := x/c
        
        ab_m := x/(lcm(a, b))
        ac_m := x/(lcm(a, c))
        bc_m := x/(lcm(b, c))

        abc_m := x/(lcm(lcm(a, b), c))

        return (
            a_m + b_m + c_m -
            (ab_m + ac_m + bc_m) +
            abc_m)


    }




    res := max(a, b, c) * n
    l, r := min(a, b, c), res

    for l <= r {
        mid := l + (r - l)/2
        if mid < 0 {
            fmt.Println(l, r, mid)
        }
        lesser := count(mid)
        switch {
        case lesser < n:
            l = mid + 1
        default:
            res = mid
            r = mid - 1

        }
    }




    return res

    
}

