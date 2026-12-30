# Limite de uma sequência

## A definição épsilon

Uma sequência \(a_n\) tende a \(L\) quando todo \(\epsilon\) positivo admite um índice \(N\) tal que \(|a_n-L|<\epsilon\) para todo \(n>N\). Tome \(a_n = 1/n\) e \(L = 0\). A desigualdade \(1/n < \epsilon\) vale a partir do momento em que \(n > 1/\epsilon\), então \(\epsilon = 0,01\) exige \(N = 100\), enquanto \(\epsilon = 0,001\) exige \(N = 1000\). O índice depende da tolerância.

## Leis dos limites

Somas, produtos e quocientes de sequências convergentes convergem para a combinação correspondente, desde que o limite do denominador não seja zero. Se \(a_n \to 3\) e \(b_n \to 5\), então \(2a_n - b_n \to 6 - 5 = 1\), o produto \(a_n b_n \to 15\) e o quociente \(a_n/b_n \to 3/5\). Cada passo cita um limite já conhecido, de modo que nenhum novo argumento com épsilon é necessário.

## Um limite racional

Divida numerador e denominador pela maior potência de \(n\) presente. Para \(a_n = (3n^2+2n)/(n^2-7)\), a divisão por \(n^2\) dá \((3+2/n)/(1-7/n^2)\), que tende a 3. Em \(n = 100\) o valor é \(30200/9993 \approx 3,022\), logo acima de 3, como prevê a correção positiva. Os graus decidem o resultado: um numerador de grau maior diverge e um denominador de grau maior dá zero.

Uma resposta completa nomeia a relação, substitui os dados e enuncia o resultado na linguagem do problema. Quando houver um segundo método disponível, compare os dois resultados antes de prosseguir.
