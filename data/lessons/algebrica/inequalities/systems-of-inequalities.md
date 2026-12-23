> Conteúdo adaptado de [Algebrica](https://algebrica.org/systems-of-inequalities/), CC BY-NC 4.0

## Sistemas lineares de inequações em uma variável

Um sistema de inequações é uma coleção de duas ou mais inequações que envolvem uma ou várias variáveis e são consideradas simultaneamente. O objetivo é determinar o conjunto de todos os valores das variáveis que satisfazem todas as inequações do sistema ao mesmo tempo. Em outras palavras, a solução é dada pela região comum (ou pela interseção) dos conjuntos-solução individuais associados a cada inequação.

Nesta seção, focamos em sistemas lineares envolvendo uma única variável real \( x \). Tais sistemas tipicamente consistem em inequações do primeiro grau e podem ser escritos na forma geral:

\[\begin{cases} f_1(x) \geq 0 \\\\[0.6em] f_2(x) \geq 0 \\\\[0.6em] \quad \quad \quad \vdots \\\\[0.6em] f_k(x) \geq 0 \end{cases} \]

onde \( f_i(x) \) são funções ou expressões envolvendo a variável \( x \) e a relação pode ser qualquer sinal de inequação: \( <, \leq, >, \geq \). Um sistema sem soluções é chamado de sistema inconsistente. Se mesmo uma única inequação do sistema não tiver solução, todo o sistema é considerado inconsistente.

Na seção sobre [inequações lineares](<../linear-inequalities>), vimos exemplos de como resolver inequações envolvendo a [função valor absoluto](<../absolute-value-function>). Nesses casos, é necessário usar um sistema de inequações para encontrar a solução. Vejamos outro exemplo de como resolver um sistema de inequações lineares.

## Exemplo 1

Considere o seguinte sistema de inequações lineares:

\[\begin{cases} 3x + 6 > 0 \\\\[0.6em] x - 3 \geq 0 \\\\[0.6em] 9 - x > 0 \end{cases} \]

Precisamos encontrar os valores de \( x \) que satisfazem simultaneamente as três inequações. Resolvendo as inequações individuais, obtemos:

\[\begin{cases} 3x + > -6 \rightarrow x > -2\\\\[0.6em] x \geq 3 \\\\[0.6em] -x > -9 \rightarrow x < 9 \end{cases} \]

Temos, portanto, três intervalos: \(x > -2\), \(x \geq 3\), \(x<9\). Como mencionado, a solução do sistema é aquela que satisfaz as três inequações simultaneamente. Vamos representar os valores na reta numérica e determinar o intervalo comum que atende aos requisitos.

| \[-2\]| \[3\]| \[9\]|   
---|---|---|---|---  
| | | |   
| | | |   
| | | |   
| | | |   
| | | |   
  
A solução do sistema é: \[x \in [3, 9)\]

##### Esse intervalo inclui o 3 e exclui o 9. Para uma discussão mais detalhada da estrutura e da interpretação dos intervalos, consulte a [entrada dedicada](<../determining-the-domain-of-a-function/>).

## Estratégia geral para resolver sistemas de inequações

O que vimos é um sistema muito simples de três inequações lineares envolvendo a variável \( x \). Sistemas de inequações podem ser muito mais complexos e podem incluir funções racionais, [raízes](<../radicals>), [potências](<../powers/>), [logaritmos](<../logarithms>), exponenciais e [funções trigonométricas](<../sine-and-cosine>).

Embora o procedimento específico de resolução dependa da forma particular e das propriedades das funções envolvidas, o princípio geral permanece o mesmo: os valores admissíveis são aqueles que satisfazem todas as inequações do sistema simultaneamente, ou seja, a interseção de seus conjuntos-solução individuais.

Em geral, a solução de um sistema de inequações segue uma sequência bem definida de passos. O procedimento típico é o seguinte:

  * Resolva cada inequação individualmente e determine seu conjunto-solução correspondente.
  * Quando apropriado, represente os conjuntos-solução na reta real para visualizar os intervalos resultantes.
  * Identifique a interseção de todos os conjuntos-solução, pois apenas os valores compartilhados por todas as inequações satisfazem o sistema.
  * Expresse a solução final usando a notação de intervalos apropriada, garantindo que as inclusões e exclusões nos extremos sejam indicadas corretamente.


##### Essa abordagem estruturada fornece um arcabouço confiável que pode ser adaptado a uma grande variedade de problemas. À medida que a complexidade das funções envolvidas aumenta, os mesmos princípios orientam a análise, garantindo que cada passo permaneça logicamente fundamentado e metodologicamente consistente.

## Exemplo 2

Considere o seguinte sistema de inequações lineares:

\[\begin{cases} \log_2(2x+4) > \log_2(x) \\\\[0.9em] x - 2 > 0 \end{cases} \]

Para resolver essa inequação, primeiro precisamos determinar o [domínio](<../determining-the-domain-of-a-function/>) do logaritmo. Um logaritmo é definido apenas quando seu argumento é maior que zero. Portanto, neste caso, temos:

\[\begin{align} &2x + 4 > 0 \rightarrow x > -2 \\\\[0.6em] &x > 0 \rightarrow x > 0 \end{align} \]

A interseção dessas duas condições resulta em \( x > 0 \). Nesta etapa, voltamo-nos para a primeira inequação. Como os logaritmos \( \log_2(2x + 4) \) e \( \log_2(x) \) têm a mesma base, a inequação pode ser analisada comparando diretamente os argumentos das duas expressões logarítmicas.

\[2x+4 > x \rightarrow x > -2\]

Agora, intersectando essa solução com o domínio do logaritmo, obtemos \( x > 0 \). Considerando a segunda inequação, obtemos \( x > 2 \). Agora, vamos verificar onde as duas soluções são satisfeitas simultaneamente:

| \[0\]| \[2\]|   
---|---|---|---  
| | |   
| | |   
| | |   
| | |   
  
A solução do sistema é: \[x> 2\]

## Sistemas de inequações com várias variáveis

Existem também sistemas de inequações mais complexos, constituídos por \( k \) inequações envolvendo \( m \) variáveis, com a forma geral:

\[\begin{cases} f_1(x_1, x_2, \ldots x_m) \geq 0 \\\\[0.6em] f_2(x_1, x_2, \ldots x_m) \geq 0 \\\\[0.6em] \quad \quad \quad \vdots \\\\[0.6em] f_k(x_1, x_2, \ldots x_m) \geq 0 \end{cases} \]

Esses sistemas exigem métodos de resolução mais avançados, como métodos gráficos, análise de sinais, programação linear e diversas técnicas numéricas. Por isso, serão abordados com mais detalhes em outras seções.
