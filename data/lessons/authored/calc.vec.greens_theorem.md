# Teorema de Green

## Fronteira e interior

O teorema de Green iguala uma integral ao longo de uma curva fechada a uma integral sobre a região que ela delimita:

\[\oint_C P\,dx + Q\,dy = \iint_R \left(\frac{\partial Q}{\partial x} - \frac{\partial P}{\partial y}\right) dA.\]

O lado esquerdo é uma medição na fronteira e o lado direito uma medição no interior, e o teorema afirma que os dois coincidem quando a fronteira é percorrida no sentido anti-horário.

## Área a partir de uma integral de fronteira

Escolhendo \(P = 0\) e \(Q = x\), o integrando do lado direito se torna igual a 1, de modo que a integral dupla é apenas a área da região e a integral de fronteira a calcula. Para um retângulo da origem até \((4, 3)\), isso dá \(4 \times 3 = 12\).

A mesma ideia calcula a área de uma região cuja fronteira é fácil de parametrizar e cuja forma não é.

## Orientação

Inverter o sentido de percurso inverte o sinal da integral de fronteira, de modo que a convenção anti-horária faz parte do enunciado, e não é um detalhe. Para uma região com buracos, a fronteira externa é percorrida no sentido anti-horário e cada fronteira interna no sentido horário, o que mantém a área delimitada positiva.
