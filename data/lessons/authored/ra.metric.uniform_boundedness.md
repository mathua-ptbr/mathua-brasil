# O princípio da limitação uniforme

O princípio da limitação uniforme transforma cotas pontuais sobre uma família de operadores em uma cota uniforme sobre suas normas. Ele exige completude e se apoia na categoria de Baire.

## Cotas pontuais

Sejam \(T_\alpha\) operadores limitados de um espaço de Banach \(X\) em um espaço normado \(Y\). Se \(\sup_\alpha \|T_\alpha x\| < \infty\) para cada \(x\), então \(\sup_\alpha \|T_\alpha\| < \infty\). A hipótese é pontual, e a conclusão é uniforme sobre todo o espaço.

## O argumento de Baire

Os conjuntos \(F_n = \{x : \sup_\alpha \|T_\alpha x\| \le n\}\) são fechados e cobrem \(X\). A categoria de Baire fornece um \(F_n\) com interior não vazio, de modo que uma bola de raio \(r\) é limitada por \(n\). Uma mudança de escala leva a bola até a origem e fornece a cota sobre a norma \(2n/r\).

## Famílias de operadores

As somas parciais de Fourier \(S_N\) em \(C[0,1]\) têm normas que crescem como \(\log N\). Se \(\sup_N |S_N f(0)|\) fosse finito para toda função contínua \(f\), o princípio limitaria as normas. Como as normas são ilimitadas, alguma função contínua tem série de Fourier divergente na origem. O princípio garante essa existência sem nomear a função.

Uma cota pontual é mais fraca do que parece, e a completude a eleva a uma cota sobre as normas.
