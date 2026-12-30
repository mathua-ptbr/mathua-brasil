# A desigualdade de Cauchy-Schwarz

A desigualdade de Cauchy-Schwarz limita um produto interno pelo produto de duas normas. É a desigualdade por trás da desigualdade triangular e da noção de ângulo em um espaço com produto interno geral.

## O produto interno

Um produto interno é linear em cada argumento, simétrico e positivo definido. Em \(\mathbb{R}^3\), tome \(x = (1,2,2)\) e \(y = (2,0,1)\). O produto interno entre eles é 4, e as normas são 3 e \(\sqrt{5} \approx 2,236\).

## A desigualdade

A desigualdade afirma que \(|\langle x,y\rangle| \le \|x\|\,\|y\|\). Aqui \(4 \le 3\sqrt{5} \approx 6,708\), então o limite vale com folga. A demonstração expande \(\|x - ty\|^2\) como um polinômio do segundo grau em \(t\) e usa seu discriminante não negativo.

## Igualdade e ângulo

A igualdade vale exatamente quando os vetores são dependentes. O cosseno do ângulo é \(\langle x,y\rangle/(\|x\|\|y\|) \approx 0,596\), então o ângulo é de aproximadamente 53,4 graus. Para \(y = 2x\), o cosseno é 1 e a desigualdade é uma igualdade.

A desigualdade de Cauchy-Schwarz converte um produto de normas em um limite para o produto interno, e esse limite é o que faz o ângulo e a distância concordarem em qualquer dimensão.
