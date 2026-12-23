> Conteúdo adaptado de [Algebrica](https://algebrica.org/rational-equations/), CC BY-NC 4.0

## O que são equações racionais

As equações racionais apresentam pelo menos uma fração em que o numerador e o denominador são [polinômios](<../polynomials>). Tais equações são classificadas como racionais porque podem ser expressas como a razão de dois [polinômios](<../polynomials>). Especificamente, as [equações](<../equations>) racionais têm a seguinte forma:

\[\frac{P(x)}{Q(x)}=0 \]

em que \(P(x)\) e \(Q(x)\) são polinômios e \(Q(x) \neq 0\). Lembre-se de que uma expressão polinomial é formada por uma combinação de [monômios](<../monomials>) que são somados ou subtraídos para formar a expressão completa. Um polinômio tem, portanto, a forma geral:

\[a_nx^n + a_{n-1}x^{n-1} + \dotsb + a_2x^2 + a_1x + a_0 \]

Onde:

  * \(ax^n\) é um monômio;
  * \(a\) é um número real, conhecido como coeficiente do termo;
  * \(n\) é um [inteiro](<../integers/>) não negativo, que representa o expoente da variável.


## Distinção entre equações irracionais e racionais

A principal distinção entre equações racionais e [equações irracionais](<../irrational-equations>) está em sua estrutura. As equações racionais consistem em frações com polinômios tanto no numerador quanto no denominador e podem sempre ser expressas como a razão de dois polinômios. As equações irracionais apresentam raízes de diversas ordens e soluções que não podem ser descritas como números racionais. Essas raízes são representadas usando notação de [radical](<../radicals>) e um índice que indica sua ordem.


Essa diferença fundamental é crucial para entender a natureza dessas equações. Por exemplo:

  * \(\dfrac{2s}{2x-1}\) é uma equação racional, pois a expressão contém apenas razões de termos polinomiais

  * \(\dfrac{1}{\sqrt{2x-1}}\) é uma [irracional](<../irrational-equations>), pois a variável está dentro de uma raiz.


## Como resolver equações racionais

  * O primeiro passo para resolver equações racionais é determinar os valores que anulam os denominadores. Esses valores não são soluções admissíveis porque levam a uma forma indeterminada.

  * O passo seguinte consiste em determinar o mínimo múltiplo comum (MMC) dos [polinômios](<../polynomials>) em todos os denominadores e encontrar as soluções para os polinômios no numerador.

  * Na etapa final do processo, é necessário remover os valores que anulam os denominadores e, em seguida, validar a aceitabilidade das soluções restantes para avaliar sua admissibilidade diante das condições dadas.


## Exemplo

Resolva a equação racional: \[\frac{1}{x+1} + \frac{1}{x+2} = 0\]


O primeiro passo para resolver essas equações é determinar os valores que anulam os denominadores. Esses valores não são soluções admissíveis porque levam a uma forma indeterminada:

\begin{align} x+1 = 0 \quad\quad x = -1\\\\[0.5em] x+2 = 0 \quad\quad x = -2\\\\[0.5em] \end{align}

Os valores para os quais \(x = -1\) e \(x = -2\) devem ser excluídos das soluções, pois tornariam os denominadores nulos.


Agora vamos prosseguir com os cálculos e obter:

\begin{align} &\frac{x+2}{(x+1)(x+2)} + \frac{x+1}{(x+1)(x+2)} = 0\\\\[1em] & \frac{x+2+x+1}{(x+1)(x+2)} = 0\\\\[1em] &\frac{2x+3}{(x+1)(x+2)} = 0 \end{align}


Vamos encontrar as soluções que anulam o numerador \(2x+3 = 0\) e depois verificar sua validade. A equação se reduz a uma [equação linear](<../linear-equations>) do primeiro grau, que admite uma única solução \(\large{x = -\frac{3}{2}}\). A solução não está entre os valores que anulam \(x\) no denominador; portanto, é uma solução admissível. Por fim, substituímos a solução na equação inicial e verificamos se a igualdade se mantém.

\begin{align*} \frac{1}{{-\frac{3}{2}+1}} + \frac{1}{{-\frac{3}{2}+2}} &= 0\\\\[1em] \frac{1}{{-\frac{1}{2}}} + \frac{1}{{\frac{1}{2}}} &= 0\\\\[1em] +2-2 &=0 \end{align*}

A igualdade é verificada, portanto \(x = \large(-\frac{3}{2})\) é a solução da equação.

A solução da equação é: \[x= - \frac{3}{2}\]

## Resolva as seguintes equações racionais

  * \[\text{1. } \quad \frac{3x-2}{5-2x} = 0\] [solução](<../rational-equation-a-1>)

  * \[\text{2. } \quad 1-\frac{6}{x} = -\frac{8}{x^2}\] [solução](<../rational-equation-a-2>)

  * \[\text{3. } \quad \frac{2x+1}{6} = \frac{1}{x}\] [solução](<../rational-equation-a-3>)

  * \[\text{4. } \quad \frac{1}{x+2}-\frac{1}{x-1} = \frac{2}{x^2-1}\] [solução](<../rational-equation-a-4>)

  * \[\text{5. } \quad \frac{2x}{x+1}-\frac{3}{x+5} = \frac{-8x^2}{x^2+6x+5}\] [solução](<../rational-equation-a-5>)

  * \[\text{6. } \quad \frac{4x-x}{3x+2}-\frac{1}{9x^2-4} = 0\] [solução](<../rational-equation-a-6>)

  * \[\text{7. } \quad \frac{1}{x-4} = \frac{7}{x^2+x-20} \] [solução](<../rational-equation-a-7>)

  * \[\text{8. } \quad \frac{x-5}{x^3+9x+27x+27} =0\] [solução](<../rational-equation-a-8>)

  * \[\text{9. } \quad \frac{x^2-9}{x-3} = 4\] [solução](<../rational-equation-a-9>)

  * \[\text{10. } \quad \frac{x^2+4x-5}{x-1} = \frac{x-2}{2}\] [solução](<../rational-equation-a-10>)


##### As equações propostas foram cuidadosamente elaboradas para ajudar você a consolidar sua compreensão das equações irracionais. Tente resolvê-las de forma independente antes de conferir as soluções fornecidas.

## Glossário

  * Equação racional: uma equação que apresenta pelo menos uma fração em que o numerador e o denominador são polinômios.

  * Polinômio: uma expressão formada por uma combinação de monômios que são somados ou subtraídos.

  * Monômio: um termo dentro de um polinômio, tipicamente da forma \( ax^n \), em que \( a \) é um coeficiente real e \( n \) é um expoente inteiro não negativo.

  * Numerador: a parte de cima de uma fração.

  * Denominador: a parte de baixo de uma fração.

  * Valores excluídos: valores da variável que anulam o denominador de uma expressão racional e, portanto, não são permitidos como soluções.

  * Mínimo Múltiplo Comum (MMC): o menor inteiro positivo que é múltiplo de dois ou mais inteiros ou polinômios dados. Usado para combinar frações em equações racionais.

  * Equação irracional: uma equação que apresenta raízes de variáveis, frequentemente representadas usando notação de radical.
