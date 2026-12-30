# Ondas P longitudinais e ondas S transversais

Uma pequena perturbação em um sólido elástico se propaga como ondas elásticas porque a inércia e a rigidez elástica se equilibram nas equações do movimento. Em um meio isotrópico há duas famílias de ondas de volume: as ondas P longitudinais, nas quais o movimento das partículas é paralelo à propagação e envolve tanto a rigidez de compressão quanto a de cisalhamento, e as ondas S transversais, nas quais o movimento das partículas é perpendicular à propagação e envolve apenas a rigidez de cisalhamento. As duas velocidades diferem para qualquer sólido isotrópico estável, com as ondas P sempre mais rápidas que as ondas S.

## Velocidade da onda P longitudinal

Para um sólido elástico isotrópico homogêneo ilimitado, a velocidade da onda longitudinal é
$$c_p = \sqrt{\frac{\lambda + 2\mu}{\rho}}.$$
Com os parâmetros de Lamé $\lambda = 50\text{ GPa}$ e $\mu = 30\text{ GPa}$ e densidade $\rho = 2500\text{ kg/m}^3$, $\lambda + 2\mu = 110\text{ GPa}$ e
$$c_p = \sqrt{\frac{110\times10^9}{2500}} = 6633,25\text{ m/s}.$$
O módulo da onda P $\lambda+2\mu$ combina a rigidez de cisalhamento e a rigidez volumétrica; em sólidos com comportamento de fluido com $\mu = 0$, a fórmula se reduz à velocidade acústica volumétrica $\sqrt{K/\rho}$ porque $\lambda = K$.

## Velocidade da onda S transversal

As ondas transversais envolvem apenas deformação por cisalhamento, então sua velocidade é
$$c_s = \sqrt{\frac{\mu}{\rho}}.$$
Para o módulo de cisalhamento $\mu = 30\text{ GPa}$ e densidade $\rho = 2500\text{ kg/m}^3$,
$$c_s = \sqrt{\frac{30\times10^9}{2500}} = 3,46\times10^3\text{ m/s}.$$
Como $\lambda + 2\mu > \mu$, a razão $c_p/c_s = \sqrt{(\lambda+2\mu)/\mu}$ é sempre maior que $\sqrt{4/3}$ e se aproxima de $\sqrt{2}$ para $\lambda = 0$. Um fluido ideal com $\mu = 0$ não pode sustentar ondas de cisalhamento, então $c_s = 0$, e é por isso que o som no ar é puramente longitudinal.

## Tempo de chegada da onda e módulo da onda P

Para um pulso sísmico que percorre uma distância $d$ através de uma massa rochosa homogênea, o tempo de chegada é $t = d/c_p$. Usando $E = 50\text{ GPa}$, $\nu = 0,25$ e $\rho = 2500\text{ kg/m}^3$, a velocidade da onda P expressa em módulos de engenharia é
$$c_p = \sqrt{\frac{E(1-\nu)}{\rho(1+\nu)(1-2\nu)}}.$$
Aqui o fator é $0,75/(1,25\times0,5) = 1,20$, resultando em $c_p = 4898,98\text{ m/s}$. Ao longo de $d = 10\text{ km}$, $t = 10000/4898,98 = 2,041\text{ s} = 2041,2\text{ ms}$. A chegada mais cedo das ondas P em relação às ondas S em um sismógrafo é a base para localizar epicentros de terremotos e inferir propriedades das rochas.

## Definições e equações governantes

Seja $\mathbf{u}(\mathbf{x},t)$ o deslocamento em um meio elástico linear isotrópico homogêneo de densidade $\rho$ e parâmetros de Lamé $\lambda$ e $\mu$. A equação de Navier-Cauchy sem força de corpo é $\rho\partial^2\mathbf{u}/\partial t^2 = (\lambda+\mu)\nabla(\nabla\cdot\mathbf{u}) + \mu\nabla^2\mathbf{u}$. Usando a identidade vetorial $\nabla^2\mathbf{u} = \nabla(\nabla\cdot\mathbf{u}) - \nabla\times(\nabla\times\mathbf{u})$, a equação se separa em partes irrotacional e solenoidal. Para uma onda plana longitudinal com deslocamento paralelo à direção de propagação, $\nabla\cdot\mathbf{u} \ne 0$ e $\nabla\times\mathbf{u} = 0$, resultando em $\partial^2 u/\partial t^2 = c_p^2\nabla^2 u$ com $c_p^2 = (\lambda+2\mu)/\rho$. Para uma onda plana transversal com deslocamento perpendicular à propagação, $\nabla\cdot\mathbf{u} = 0$ e o rotacional é não nulo, resultando em $c_s^2 = \mu/\rho$. Expressando $\lambda$ e $\mu$ em termos de $E$ e $\nu$, obtém-se $c_p = \sqrt{E(1-\nu)/[\rho(1+\nu)(1-2\nu)]}$ e $c_s = \sqrt{E/[2\rho(1+\nu)]}$. A estabilidade exige $\mu > 0$ e $\lambda+2\mu/3 > 0$, e $c_p > c_s$ sempre que $\lambda+2\mu > \mu$, o que sempre vale para $\lambda > -\mu$; a faixa estável fornece $c_p/c_s$ entre $\sqrt{4/3}$ e infinito, dependendo do coeficiente de Poisson.

## Dedução

Suponha um deslocamento de onda plana $\mathbf{u} = \mathbf{A}\,e^{i(k\mathbf{n}\cdot\mathbf{x}-\omega t)}$ com vetor de onda $k\mathbf{n}$ e frequência angular $\omega$. Substitua as derivadas espaciais por $ik\mathbf{n}\cdot$ e as derivadas temporais por $-i\omega$. A equação de Navier-Cauchy se torna $-\rho\omega^2\mathbf{A} = -k^2[(\lambda+\mu)(\mathbf{n}\cdot\mathbf{A})\mathbf{n} + \mu\mathbf{A}]$. Se $\mathbf{A}$ é paralelo a $\mathbf{n}$, o colchete é $(\lambda+2\mu)\mathbf{A}$ e $\omega^2/k^2 = (\lambda+2\mu)/\rho$, fornecendo $c_p$. Se $\mathbf{A}$ é perpendicular a $\mathbf{n}$, o primeiro termo se anula e $\omega^2/k^2 = \mu/\rho$, fornecendo $c_s$. A relação de dispersão é linear, então essas ondas de volume são não dispersivas em um meio homogêneo ilimitado. O tempo de chegada ao longo de uma distância $d$ é simplesmente $d/c$, e a diferença de tempo de percurso entre as ondas P e S cresce linearmente com a distância, o que permite localizar terremotos quando ambas as fases são registradas.

## Exemplo resolvido

Uma massa rochosa tem $\lambda = 50\text{ GPa}$, $\mu = 30\text{ GPa}$ e $\rho = 2500\text{ kg/m}^3$. Encontre as velocidades das ondas P e S e, em seguida, encontre o tempo de percurso da onda P ao longo de $10\text{ km}$ para $E = 50\text{ GPa}$ e $\nu = 0,25$.
1. Velocidade da onda P: $c_p = \sqrt{(50+60)\times10^9/2500} = 6633,25\text{ m/s}$.
2. Velocidade da onda S: $c_s = \sqrt{30\times10^9/2500} = 3464,10\text{ m/s}$.
3. Razão: $c_p/c_s = 1,915$.
4. Velocidade pelos módulos de engenharia: $c_p = \sqrt{50\times10^9(0,75)/[2500(1,25)(0,5)]} = 4898,98\text{ m/s}$.
5. Tempo de percurso: $t = 10000/4898,98 = 2,041\text{ s} = 2041,2\text{ ms}$.
A razão acima de $\sqrt{4/3}$ indica coeficiente de Poisson positivo e um meio sólido, e não fluido.

## Contraexemplo

Um estudante modela o som na água usando $c = \sqrt{(\lambda+2\mu)/\rho}$ com a viscosidade de cisalhamento não nula da água interpretada como um módulo de cisalhamento elástico $\mu$. Em um fluido em repouso, a tensão de cisalhamento é zero para qualquer deformação de cisalhamento estática, então o módulo de cisalhamento elástico é zero; a viscosidade resiste à taxa de cisalhamento, não à deformação de cisalhamento, e não sustenta ondas elásticas transversais em propagação. Definir $\mu = 0$ na fórmula do sólido fornece a velocidade acústica longitudinal correta a partir do módulo volumétrico. Tratar fluidos viscosos como sólidos com $\mu$ pequeno preveria erroneamente ondas de cisalhamento fracas na água.

## Erro comum

O erro mais comum é usar $c = \sqrt{E/\rho}$ para uma onda P volumétrica, omitindo o fator do coeficiente de Poisson que leva em conta a restrição lateral. Essa expressão se aplica a uma barra fina com superfícies laterais livres, não a um meio tridimensional ilimitado. Outro erro é confundir $\lambda$ como comprimento de onda com o parâmetro de Lamé $\lambda$; em contextos de ondas, o símbolo deve ser desambiguado. Por fim, inverter as velocidades P e S ou atribuir velocidade não nula às ondas S em um fluido ideal indica um erro de sinal ou constitutivo.

## Conceitos relacionados

Esta aula se baseia nas equações de Navier-Cauchy da elastodinâmica e nos parâmetros de Lamé, no módulo de Young e no coeficiente de Poisson. Ela fornece a base para a sismologia, a avaliação não destrutiva por ultrassom e a propagação de ondas acústicas em sólidos e fluidos.
