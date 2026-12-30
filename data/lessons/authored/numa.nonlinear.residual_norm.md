# Normas de resíduo

O resíduo mede o quão distante a iterada atual está de satisfazer a equação. Sua norma fornece um teste de parada computável, embora limite o erro apenas por meio do condicionamento.

## Definição

Para \(F(x)=0\) o resíduo é \(F(x)\); para \(Ax=b\) é \(b-Ax\). A norma euclidiana é a raiz quadrada da soma dos quadrados.

## Teste relativo

Dividir pela norma do lado direito fornece uma medida livre de escala. Uma tolerância de \(10^{-8}\) exige oito algarismos significativos no resíduo.

## Relação com o erro

O erro é limitado pelo inverso do jacobiano vezes o resíduo. Um problema mal condicionado pode ter resíduo pequeno e erro grande.

Para verificar seu entendimento, forme o resíduo, divida pelo lado direito e relacione o resíduo com o erro.

Um resíduo pequeno é evidência de convergência, não prova de exatidão.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
