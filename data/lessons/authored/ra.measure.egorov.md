# Teorema de Egorov

O teorema de Egorov transforma convergência quase em toda parte em convergência uniforme depois que um conjunto pequeno é descartado. Ele exige um espaço de medida finita.

## Convergência quase uniforme

Em um espaço de medida finita, se \(f_n \to f\) quase em toda parte, então para todo \(\varepsilon > 0\) existe um conjunto mensurável \(A\) com \(\mu(A) < \varepsilon\) tal que \(f_n \to f\) uniformemente no complementar. A convergência é chamada quase uniforme.

## O conjunto excepcional

O conjunto \(A\) reúne os pontos onde a convergência é lenta. Em \([0,1]\), as funções \(t^n\) convergem para 0 ponto a ponto, mas não uniformemente. Tome \(A = (0,99; 1]\), de medida 0,01. No complementar, o supremo de \(t^n\) é \(0,99^n\), que fica abaixo de 0,01 quando \(n > 458\).

## Medida finita

A finitude é essencial. Na reta, as funções \(1_{[n, n+1]}\) convergem para 0 ponto a ponto, mas qualquer conjunto no qual a convergência seja uniforme deve deixar de fora quase todo o intervalo distante. Seu complementar tem, então, medida infinita, e não existe conjunto excepcional pequeno.

O teorema de Egorov diz que a convergência ponto a ponto é uniforme depois que um conjunto pequeno é removido, e a medida finita é o preço dessa remoção.
