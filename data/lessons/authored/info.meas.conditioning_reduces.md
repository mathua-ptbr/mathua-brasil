# O condicionamento reduz a entropia e a subaditividade

Observar informação lateral não pode aumentar a incerteza esperada. Formalmente, \(H(X\mid Y)\le H(X)\) e \(H(X,Y)\le H(X)+H(Y)\) são duas faces do mesmo enunciado de não negatividade para a informação mútua, com igualdade caracterizada pela independência.

## O condicionamento não pode aumentar a entropia

Para variáveis discretas \(X\) e \(Y\) em alfabetos finitos,
\[H(X\mid Y)=H(X,Y)-H(Y)=H(X)-I(X;Y)\le H(X).\]
A demonstração é imediata a partir de \(I(X;Y)=D(p_{XY}\Vert p_Xp_Y)\ge 0\) pela desigualdade de Gibbs. A igualdade vale se e somente se \(X\) e \(Y\) são independentes. O mesmo argumento fornece \(H(X\mid Y,Z)\le H(X\mid Y)\), pois o condicionamento é a média de um funcional de entropia condicional sobre a distribuição de \(Y\), e acrescentar \(Z\) só pode remover incerteza.

## Subaditividade da entropia conjunta

Como \(H(X,Y)=H(X)+H(Y\mid X)\le H(X)+H(Y)\), a entropia conjunta é subaditiva. A folga \(H(X)+H(Y)-H(X,Y)=I(X;Y)\) é exatamente a informação mútua. Para \(n\) variáveis, aplicando repetidamente a regra da cadeia, obtém-se \(H(X_1,\dots,X_n)\le \sum_i H(X_i)\), com igualdade se e somente se as variáveis são mutuamente independentes. A entropia conjunta também é não negativa para variáveis discretas e é no máximo o logaritmo do tamanho do suporte.

## Condições de igualdade e condicionamento redundante

A igualdade \(H(X\mid Y)=H(X)\) exige \(I(X;Y)=0\), o que, para variáveis discretas finitas, é equivalente à independência de \(X\) e \(Y\). Condicionar a uma variável \(Z\) que é função determinística de \(X\) leva \(H(X\mid Z)\) a zero. Condicionar a uma variável independente de \(X\) deixa a entropia inalterada. Quando \(Y\) é uma observação ruidosa, a redução \(I(X;Y)\) é estritamente positiva sempre que o canal revela alguma informação sobre \(X\).

## Dedução

A desigualdade de Gibbs fornece \(I(X;Y)=D(p_{XY}\Vert p_Xp_Y)\ge0\), com igualdade se e somente se \(p_{XY}=p_Xp_Y\). Como \(I(X;Y)=H(X)-H(X\mid Y)\), essa desigualdade se rearranja para \(H(X\mid Y)\le H(X)\). Somando e subtraindo \(H(Y)\), obtém-se \(H(X,Y)=H(X)+H(Y\mid X)\le H(X)+H(Y)\), que é a subaditividade. Aplicando a mesma não negatividade às leis condicionais para cada valor de \(Y\), obtém-se \(H(X\mid Y,Z)\le H(X\mid Y)\).

## Exemplo resolvido

Seja \(X\) um bit justo e seja \(Y\) o resultado de \(X\) passado por um canal binário simétrico com probabilidade de erro \(1/4\). Então \(H(X)=1\) bit. Como \(X\) é uniforme, a posteriori dado qualquer valor de saída também é Bernoulli com probabilidade de erro \(1/4\) em relação ao bit transmitido, de modo que toda distribuição condicional tem entropia \(h_2(1/4)=0,811278\) bits. Logo, \(H(X\mid Y)=0,811278\) bits e a redução é
\[H(X)-H(X\mid Y)=1-0,811278=0,188722\text{ bits}=I(X;Y).\]
Para testar a subaditividade, considere uma lei conjunta \(2\times 2\) com contagens 4, 2, 1, 1 em um total de 8. O cálculo direto fornece \(H(X)+H(Y)-H(X,Y)>0\), coincidindo com a informação mútua da tabela.

## Contraexemplo

É possível que um evento de condicionamento específico tenha entropia condicional maior que \(H(X)\). Seja \(X\) assumindo os valores 0, 1, 2 com probabilidades 0,8, 0,1, 0,1, de modo que \(H(X)=0,921928\) bits. Seja \(Y=1\) exatamente quando \(X\in\{1,2\}\). Então \(H(X\mid Y=1)=1\) bit, o que excede \(H(X)\). Fazendo a média sobre \(Y\), obtém-se \(0,2\cdot 1+0,8\cdot 0=0,2\le H(X)\), de modo que a desigualdade diz respeito à esperança, e não a cada evento individual.

### Erro comum

Os estudantes às vezes afirmam que o condicionamento nunca aumenta qualquer entropia condicional ou que \(H(X,Y)\) é sempre menor que cada marginal. A desigualdade média \(H(X\mid Y)\le H(X)\) está correta, enquanto valores individuais de condicionamento podem exceder \(H(X)\). Além disso, \(H(X,Y)\ge \max(H(X),H(Y))\) vale para variáveis discretas, de modo que pensar que a entropia conjunta pode ficar abaixo de uma marginal é outro equívoco.

## Conceitos relacionados

Esta aula se apoia na concavidade e nas desigualdades de soma de logaritmos e dá suporte à informação mútua, à subaditividade e à desigualdade de processamento de dados.
