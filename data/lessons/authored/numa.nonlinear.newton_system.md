# Método de Newton para sistemas

O método de Newton para um sistema resolve um modelo linear a cada iteração e atualiza pela sua solução. O jacobiano substitui a derivada escalar.

## O passo

Resolva \(J(x_k)s_k=-F(x_k)\), depois faça \(x_{k+1}=x_k+s_k\). O jacobiano é \(n\times n\) e muda a cada passo.

## Convergência local

Perto de uma raiz simples, o erro é elevado ao quadrado a cada passo. Longe de uma raiz, o passo pode ser grande ou o jacobiano pode ser singular.

## Custo

Cada passo exige uma avaliação do jacobiano e uma resolução linear que custa \(O(n^{3})\) no caso denso. Métodos quase-Newton trocam esse custo por convergência mais lenta.

Para verificar sua compreensão, calcule o jacobiano, eleve o erro ao quadrado e conte as entradas do jacobiano.

O jacobiano é toda a dificuldade do método de Newton em mais de uma variável.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a convergir, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
