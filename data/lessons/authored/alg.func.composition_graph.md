# Composição a partir de gráficos

A composição encadeia duas funções. A saída da função interna torna-se a entrada da função externa. Quando ambas as funções são apresentadas como gráficos ou tabelas, o trabalho é uma sequência de duas leituras em vez de uma única fórmula.

## Lendo primeiro a função interna

Para \((f \circ g)(x)\), a função interna é \(g\). Leia \(g(x)\) primeiro e, em seguida, use esse número como entrada de \(f\). A notação é lida de dentro para fora, ainda que o símbolo \(f\) apareça primeiro.

Suponha que um gráfico de \(g\) forneça \(g(2) = 3\), e um gráfico de \(f\) forneça \(f(3) = 7\). Então \((f \circ g)(2) = 7\). O valor intermediário 3 é a ponte entre os dois gráficos.

A ordem não é opcional. Usar \(f(2)\) e depois \(g\) desse valor calcula uma composição diferente, e os dois resultados geralmente não coincidem.

## Compondo na outra ordem

A composição \((g \circ f)(x)\) inverte os papéis. Agora \(f\) é interna e \(g\) é externa. Leia \(f(x)\) primeiro e use o resultado como entrada de \(g\).

Com os mesmos valores, \(f(2) = 3\) e \(g(3) = 7\) fariam \((g \circ f)(2) = 7\) também, mas isso é uma coincidência dos números escolhidos. Em geral, \((f \circ g)(x)\) e \((g \circ f)(x)\) são funções diferentes.

A composição não é comutativa. Ela é associativa, então três funções podem ser agrupadas de qualquer maneira, mas trocar a ordem de duas altera o resultado.

## Compondo uma função com ela mesma

A composição \((f \circ f)(x)\) aplica a mesma regra duas vezes. Primeiro calcule \(f(x)\) e, em seguida, substitua essa saída novamente em \(f\).

Para \(f(x) = 2x + 1\), \(f(3) = 7\) e \(f(7) = 15\), logo \((f \circ f)(3) = 15\). A regra geral é \((f \circ f)(x) = 2(2x+1)+1 = 4x+3\), que fornece 15 em \(x = 3\).

A leitura do gráfico torna o passo repetido visível. Comece na entrada sobre o eixo horizontal, vá até o gráfico de \(f\) e use a altura como a próxima entrada. Repetir o movimento é compor a função com ela mesma.
