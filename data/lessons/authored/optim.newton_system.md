# O sistema de Newton de ponto interior

O sistema de Newton de um método de ponto interior é o sistema linear resolvido a cada iteração. Sua matriz é simétrica indefinida e seu lado direito contém os resíduos.

## A forma em blocos

Com restrições de igualdade, a matriz é um bloco hessiano, um bloco de restrições e um canto nulo. O bloco hessiano carrega um termo diagonal proveniente da barreira que o mantém positivo definido no subespaço viável.

## O complemento de Schur

Eliminar o bloco primal deixa o bloco de restrições vezes a inversa da hessiana vezes sua transposta. O resultado é um sistema menor para os multiplicadores, muitas vezes a resolução mais barata.

## O condicionamento

À medida que o parâmetro cai, o termo diagonal cresce e o sistema torna-se mal condicionado. A regularização ou uma ordem de eliminação diferente mantém a fatoração utilizável.

Para verificar sua compreensão, identifique os blocos, elimine o bloco primal e calcule um termo diagonal.

O sistema de Newton é onde mora o custo de um método de ponto interior.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva uma instância numérica de cada uma antes de prosseguir. Escreva o primeiro passo de cada instância antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se uma instância se recusar a se resolver, redesenhe-a com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
