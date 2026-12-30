# Impossibilidade de estratégia e Gibbard-Satterthwaite

Gibbard-Satterthwaite é a contraparte de compatibilidade de incentivos do teorema de Arrow. Ele afirma que qualquer função de escolha social sobrejetora e à prova de estratégia com pelo menos três resultados é ditatorial. A propriedade de ser à prova de estratégia exige que a declaração sincera seja uma estratégia fracamente dominante para cada eleitor. O teorema explica por que nenhum esquema de votação não ditatorial pode eliminar a manipulação estratégica em domínios de preferências irrestritos em geral.

## À prova de estratégia e regras ditatoriais

Uma função de escolha social é à prova de estratégia se nenhum eleitor pode obter um resultado mais preferido ao declarar preferências falsas, independentemente das declarações dos outros. Gibbard-Satterthwaite diz que uma regra sobrejetora e à prova de estratégia com pelo menos três resultados deve ser ditatorial. Com $n$ eleitores, escolher um eleitor cuja primeira escolha é sempre selecionada produz $n$ funções de escolha social ditatoriais. Por exemplo, com $n=12$ eleitores há 12 regras ditatoriais, uma para cada possível ditador. O resultado depende de domínio irrestrito e de pelo menos três alternativas.

## Manipulação de coalizões e declarações

Quando uma regra não é à prova de estratégia, um ou mais eleitores podem lucrar ao declarar preferências falsas. Uma coalizão de tamanho $k$ entre $n$ eleitores pode ser escolhida de
$$\binom{n}{k}$$
maneiras. Por exemplo, com $n=20$ eleitores e uma coalizão manipuladora de tamanho 3, há $\binom{20}{3}=1140$ possíveis grupos coordenados. As coalizões importam porque a manipulação pode exigir que vários eleitores coordenem uma declaração falsa conjunta para alterar o resultado. O princípio da revelação e a literatura de desenho de mecanismos estuda quando tal manipulação pode ser eliminada restringindo preferências ou resultados.

## Ganhos de manipulação e medidas de incentivo

Se a declaração sincera de um eleitor produz utilidade de resultado $u$ e uma declaração manipuladora produz utilidade $v$, o ganho de utilidade da manipulação é
$$v-u.$$
Por exemplo, com pagamento sincero 14 e pagamento manipulado 25, o ganho é 11, então o eleitor tem um incentivo estrito para declarar falsamente. Uma regra é à prova de estratégia exatamente quando esse ganho é não positivo para cada eleitor, cada perfil e cada declaração falsa disponível. Um eleitor só altera uma declaração quando o resultado induzido melhora, o que mantém a verificação de manipulação local à desviação de um único eleitor.

## Definição

Seja $N$ um conjunto finito de eleitores com preferências sobre um conjunto finito de resultados $X$ com $|X|\ge3$. Uma função de escolha social $f$ associa cada perfil de preferências a um resultado em $X$. $f$ é sobrejetora se todo resultado em $X$ é escolhido para algum perfil. $f$ é à prova de estratégia se, para cada eleitor $i$, cada perfil de preferências dos outros e cada par de declarações $\succ_i,\succ_i'$, $f(\succ_i,\succ_{-i})\succeq_i f(\succ_i',\succ_{-i})$. $f$ é ditatorial com ditador $d$ se $f$ sempre seleciona o resultado mais preferido do eleitor $d$. O teorema de Gibbard-Satterthwaite afirma que toda função de escolha social sobrejetora e à prova de estratégia com pelo menos três resultados em um domínio irrestrito é ditatorial.

## Dedução

Para uma regra ditatorial com ditador $d$, o eleitor $d$ sempre obtém seu resultado preferido sob qualquer declaração, então nenhuma declaração falsa pode melhorar seu resultado; os outros eleitores não podem afetar o resultado, então a declaração sincera também é ótima para eles. Logo, as $n$ regras ditatoriais são à prova de estratégia e sobrejetoras. O teorema de Gibbard-Satterthwaite prova a recíproca reduzindo uma função de escolha social sobrejetora e à prova de estratégia a uma função de bem-estar social que satisfaz os axiomas de Arrow e então aplicando o teorema da impossibilidade de Arrow: a propriedade de ser à prova de estratégia implica uma propriedade de monotonicidade e independência análoga à IIA, e a não ditatorialidade contradiria o resultado de Arrow. Assim, apenas as $n$ regras ditatoriais sobrevivem entre as regras sobrejetoras e à prova de estratégia com pelo menos três resultados.

## Exemplo resolvido

Uma eleição com $n=12$ eleitores e pelo menos três resultados deve usar uma regra ditatorial se for sobrejetora, à prova de estratégia e definida sobre todas as preferências estritas. Há 12 escolhas possíveis de ditador, portanto 12 tais regras. Uma coalizão de $k=3$ eleitores pode ser formada de $\binom{12}{3}=220$ maneiras. Se a declaração sincera de um eleitor dá utilidade 14 e uma declaração manipulada dá utilidade 25, o ganho é $11>0$, violando a propriedade de ser à prova de estratégia para essa regra.

## Contraexemplo

A votação por maioria sobre duas alternativas é à prova de estratégia porque declarar falsamente só pode não ajudar se a declaração do eleitor for decisiva, e a regra satisfaz as exceções de Gibbard-Satterthwaite quando há apenas dois resultados. Com três ou mais resultados, porém, a votação por pluralidade pode ser manipulada: um eleitor cujo candidato favorito dificilmente vencerá pode classificar um segundo candidato de compromisso em primeiro lugar para alterar o vencedor. Isso demonstra que regras não ditatoriais geralmente falham em ser à prova de estratégia.

### Erro comum

Os estudantes às vezes pensam que ser à prova de estratégia significa que os eleitores sempre declaram honestamente porque declarar honestamente é prescrito por lei ou hábito. É uma propriedade estratégica: para cada perfil, a declaração sincera deve produzir um resultado pelo menos tão bom quanto qualquer declaração falsa. Além disso, o teorema exige pelo menos três resultados e uma regra sobrejetora, não restrições arbitrárias.

## Conceitos relacionados

Esta lição se baseia no teorema da impossibilidade de Arrow. Ela fornece a base para Mecanismos diretos e o princípio da revelação.
