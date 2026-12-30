# Imputações e o núcleo de um jogo coalicional

Uma imputação é um vetor de pagamentos que esgota o valor da grande coalizão e dá a cada jogador pelo menos o seu valor individual. O núcleo reforça a racionalidade individual ao exigir que toda coalizão receba pelo menos o que poderia obter por conta própria. As alocações do núcleo são estáveis contra bloqueios coalicionais, e o núcleo pode ser vazio quando as demandas das coalizões não podem ser reconciliadas.

## Eficiência e racionalidade individual

Uma imputação $x=(x_1,\dots,x_n)$ satisfaz a eficiência $\sum_{i\in N}x_i=v(N)$ e a racionalidade individual $x_i\ge v(\{i\})$ para cada jogador. Em um jogo de três jogadores com valor da grande coalizão $V$ e valores individuais $v_1,v_2,v_3$, se os jogadores 1 e 2 recebem o seu mínimo $v_1$ e $v_2$, o maior pagamento possível ao jogador 3 é
$$x_3=V-v_1-v_2.$$
Por exemplo, com $V=100$, $v_1=10$, $v_2=20$ e $v_3=15$, o maior $x_3$ é 70, que é pelo menos $v_3=15$ e, portanto, define uma imputação válida.

## Restrições do núcleo para coalizões

O núcleo consiste nas imputações $x$ que satisfazem $\sum_{i\in S}x_i\ge v(S)$ para toda coalizão $S\subseteq N$. Para uma coalizão de par $\{1,2\}$ com valor $v_{12}$, a restrição é $x_1+x_2\ge v_{12}$. Se o jogador 1 recebe $x_1$ e o jogador 2 tem valor individual $v_2$, o menor pagamento admissível ao jogador 2 é
$$x_2\ge\max(v_{12}-x_1,\ v_2).$$
Por exemplo, com $v_{12}=90$, $x_1=50$ e $v_2=25$, o núcleo exige $x_2\ge40$ e a racionalidade individual exige $x_2\ge25$, de modo que o limite inferior ativo é 40.

## Não vacuidade do núcleo em um jogo simétrico

Considere um jogo simétrico de três jogadores em que todo par tem valor $p$. Sob divisão igualitária $x_i=V/3$, cada par recebe $2V/3$, de modo que as restrições do núcleo para os pares exigem $2V/3\ge p$, ou
$$V\ge\frac{3p}{2}.$$
Por exemplo, se $p=40$, o valor mínimo da grande coalizão para que a divisão igualitária esteja no núcleo é $3(40)/2=60$. Em $V=60$, a divisão igualitária dá 20 a cada jogador e 40 a cada par, atendendo exatamente ao valor do par. Abaixo de $V=60$, somar as três restrições de par exigiria $2V\ge3p=120$, o que é impossível, de modo que não existe alocação no núcleo.

## Definição

Uma imputação em um jogo de utilidade transferível $v$ sobre o conjunto de jogadores $N$ é um vetor $x\in\mathbb{R}^N$ que satisfaz a eficiência $\sum_{i\in N}x_i=v(N)$ e a racionalidade individual $x_i\ge v(\{i\})$ para todo $i\in N$. O núcleo de $v$ é o conjunto das imputações que satisfazem as restrições coalicionais fortes $\sum_{i\in S}x_i\ge v(S)$ para todo $S\subseteq N$. Equivalentemente, $x$ está no núcleo se nenhuma coalizão $S$ pode melhorar a sua alocação $x(S)$ desviando-se para o seu próprio valor $v(S)$.

## Dedução

Para a coalizão de par $\{1,2\}$, a desigualdade do núcleo é $x_1+x_2\ge v_{12}$. Dados $x_1$ e a racionalidade individual $x_2\ge v_2$, passar $x_1$ para o outro lado fornece $x_2\ge v_{12}-x_1$, e a interseção com $x_2\ge v_2$ dá o limite inferior $\max(v_{12}-x_1,v_2)$. Para o jogo simétrico de três jogadores sob divisão igualitária $x_i=V/3$, a soma do par é $2V/3$, e impô-la pelo menos igual a $p$ fornece $V\ge3p/2$; as três restrições de par são idênticas por simetria. Se essa desigualdade falha, toda imputação dá a algum par menos que $p$, e esse par bloqueia.

## Exemplo resolvido

Um jogo de três jogadores tem valor da grande coalizão $V=120$ e valores individuais $v_1=10$, $v_2=20$, $v_3=30$. A alocação $x=(30,30,60)$ é uma imputação porque $30+30+60=120$ e cada componente é pelo menos o seu valor individual. Suponha que o par $\{1,2\}$ tenha valor 70. Então a sua alocação é apenas $30+30=60<70$, de modo que a coalizão $\{1,2\}$ bloqueia $x$ e $x$ não está no núcleo. Elevar $x_1+x_2$ para pelo menos 70 satisfaria a restrição do núcleo para esse par.

## Contraexemplo

O núcleo pode ser vazio mesmo que existam imputações. Em um jogo simétrico de três jogadores com valores de par $p=40$ e valor da grande coalizão $V=50$, qualquer imputação soma 50, de modo que as três somas de par totalizam $2V=100$. Se cada par tivesse de receber pelo menos 40, as três somas de par totalizariam pelo menos $120>100$, uma impossibilidade. Assim, nenhuma alocação satisfaz todas as restrições do núcleo para os pares e o núcleo é vazio.

### Erro comum

Os estudantes às vezes verificam apenas a eficiência e a racionalidade individual e esquecem as restrições de coalizão além dos conjuntos unitários, ou usam $x_i>v(\{i\})$ quando a definição do núcleo exige desigualdade fraca. O núcleo admite igualdade e exige todas as coalizões, não apenas a grande coalizão e os conjuntos unitários.

## Conceitos relacionados

Esta aula se baseia em Jogos coalicionais de utilidade transferível. Ela fornece a base para Coleções balanceadas e o teorema de Bondareva-Shapley, Vetores de excesso e o nucleolus, Jogos cooperativos convexos supermodulares e Casamento bilateral e aceitação diferida de Gale-Shapley.
